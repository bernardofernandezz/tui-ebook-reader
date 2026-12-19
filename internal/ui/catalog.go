package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/fetch"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/iarchive"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/store"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type catalogStage int

const (
	stageSearch catalogStage = iota
	stageItems
	stageFiles
	stageDownload
)

// catalogChrome são as linhas fora da lista: título, busca, espaço e rodapé.
const catalogChrome = 5

// catalogModel busca HQs no Internet Archive, baixa a escolhida para a
// biblioteca e devolve o caminho para o leitor abrir.
type catalogModel struct {
	libraryDir string
	pal        palette
	stage      catalogStage
	query      string
	input      textinput.Model
	spinner    spinner.Model
	bar        progress.Model
	busy       string // o que está sendo esperado; vazio quando nada
	status     string

	items     []iarchive.Item
	itemsMenu menu
	item      iarchive.Item
	files     []iarchive.File
	filesMenu menu

	file     iarchive.File
	back     catalogStage // para onde voltar se o download falhar
	done     int64
	total    int64
	cancel   context.CancelFunc
	events   chan tea.Msg
	quitting bool

	chosen string
	width  int
	height int
}

type searchMsg struct {
	items   []iarchive.Item
	byTitle bool
	err     error
}

type filesMsg struct {
	files []iarchive.File
	err   error
}

type progressMsg struct{ done, total int64 }

type downloadedMsg struct {
	path string
	err  error
}

// RunCatalog abre a busca (já pesquisando query, se houver) e devolve o
// arquivo baixado, ou "" se o usuário saiu sem baixar.
func RunCatalog(query string, cfg *store.Config) (string, error) {
	m := newCatalogModel(query, cfg)
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		return "", err
	}
	return m.chosen, nil
}

func newCatalogModel(query string, cfg *store.Config) *catalogModel {
	pal := paletteFor(cfg.Theme)
	m := &catalogModel{
		libraryDir: cfg.LibraryDir,
		pal:        pal,
		query:      strings.TrimSpace(query),
		spinner: spinner.New(spinner.WithSpinner(spinner.Dot),
			spinner.WithStyle(lipgloss.NewStyle().Foreground(pal.accent))),
		bar: progress.New(progress.WithSolidFill(string(pal.accent)), progress.WithoutPercentage()),
	}
	m.input = textinput.New()
	m.input.Prompt = "buscar HQ: "
	m.input.Placeholder = "título, personagem ou autor"
	m.input.CharLimit = 80
	m.input.SetValue(m.query)
	return m
}

func (m *catalogModel) Init() tea.Cmd {
	if m.query != "" {
		return m.search()
	}
	return m.input.Focus()
}

func (m *catalogModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.bar.Width = min(60, max(10, m.width-8))
		return m, nil

	case spinner.TickMsg:
		if m.busy == "" {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case searchMsg:
		return m, m.receiveSearch(msg)

	case filesMsg:
		return m, m.receiveFiles(msg)

	case progressMsg:
		m.done, m.total = msg.done, msg.total
		return m, m.waitDownload()

	case downloadedMsg:
		return m, m.receiveDownload(msg)

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, m.quit()
		}
		switch m.stage {
		case stageSearch:
			return m, m.updateSearch(msg)
		case stageItems:
			return m, m.updateItems(msg)
		case stageFiles:
			return m, m.updateFiles(msg)
		case stageDownload:
			if msg.String() == "esc" || msg.String() == "q" {
				m.cancel()
			}
		}
	}
	return m, nil
}

// quit espera o download cancelado terminar para não deixar o arquivo
// temporário para trás.
func (m *catalogModel) quit() tea.Cmd {
	if m.stage != stageDownload {
		return tea.Quit
	}
	m.quitting = true
	m.cancel()
	return nil
}

func (m *catalogModel) updateSearch(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "enter":
		if m.busy != "" {
			return nil
		}
		m.query = strings.TrimSpace(m.input.Value())
		if m.query == "" {
			return nil
		}
		return m.search()
	case "esc":
		if len(m.items) == 0 {
			return tea.Quit
		}
		m.input.Blur()
		m.stage = stageItems
		return nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return cmd
}

func (m *catalogModel) updateItems(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "q", "esc":
		return tea.Quit
	case "/":
		m.stage = stageSearch
		return m.input.Focus()
	case "j", "down":
		m.itemsMenu.move(1, len(m.items), m.listRows())
	case "k", "up":
		m.itemsMenu.move(-1, len(m.items), m.listRows())
	case "enter":
		if m.busy == "" {
			m.item = m.items[m.itemsMenu.cursor]
			return m.fetchFiles()
		}
	}
	return nil
}

func (m *catalogModel) updateFiles(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "q":
		return tea.Quit
	case "esc":
		m.stage = stageItems
		m.status = ""
	case "j", "down":
		m.filesMenu.move(1, len(m.files), m.listRows())
	case "k", "up":
		m.filesMenu.move(-1, len(m.files), m.listRows())
	case "enter":
		f := m.files[m.filesMenu.cursor]
		return m.download(f, strings.TrimSuffix(path.Base(f.Name), path.Ext(f.Name)))
	}
	return nil
}

func (m *catalogModel) wait(what string) tea.Cmd {
	m.busy = what
	m.status = ""
	return m.spinner.Tick
}

func (m *catalogModel) search() tea.Cmd {
	query := m.query
	return tea.Batch(m.wait("buscando "+query), func() tea.Msg {
		items, byTitle, err := iarchive.Search(context.Background(), query)
		return searchMsg{items: items, byTitle: byTitle, err: err}
	})
}

func (m *catalogModel) receiveSearch(msg searchMsg) tea.Cmd {
	m.busy, m.status = "", ""
	switch {
	case msg.err != nil:
		m.status = msg.err.Error()
	case len(msg.items) == 0:
		m.status = fmt.Sprintf("nada encontrado para “%s”; tente o título original", m.query)
	default:
		m.items = msg.items
		m.itemsMenu = menu{}
		m.stage = stageItems
		m.input.Blur()
		if !msg.byTitle {
			m.status = fmt.Sprintf("nenhum título com “%s”: resultados de outros campos; tente o título original", m.query)
		}
		return nil
	}
	m.stage = stageSearch
	return m.input.Focus()
}

func (m *catalogModel) fetchFiles() tea.Cmd {
	id := m.item.ID
	return tea.Batch(m.wait("abrindo "+m.item.Title), func() tea.Msg {
		files, err := iarchive.Files(context.Background(), id)
		return filesMsg{files: files, err: err}
	})
}

// receiveFiles baixa direto quando o item tem uma HQ só; nesse caso o título
// do item costuma ser um nome melhor que o do arquivo.
func (m *catalogModel) receiveFiles(msg filesMsg) tea.Cmd {
	m.busy = ""
	switch {
	case msg.err != nil:
		m.status = msg.err.Error()
	case len(msg.files) == 0:
		m.status = "este item não tem HQ em CBZ ou CBR"
	case len(msg.files) == 1:
		return m.download(msg.files[0], m.item.Title)
	default:
		m.files = msg.files
		m.filesMenu = menu{}
		m.stage = stageFiles
	}
	return nil
}

// download baixa para a biblioteca com o nome name; se o arquivo já estiver
// lá, só o abre.
func (m *catalogModel) download(f iarchive.File, name string) tea.Cmd {
	if name = fetch.SafeName(name); name == "" {
		name = m.item.ID
	}
	dest := filepath.Join(m.libraryDir, name+strings.ToLower(path.Ext(f.Name)))
	if _, err := os.Stat(dest); err == nil {
		m.chosen = dest
		return tea.Quit
	}
	if err := os.MkdirAll(m.libraryDir, 0o755); err != nil {
		m.status = err.Error()
		return nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.file, m.done, m.total = f, 0, f.Size
	m.back, m.stage = m.stage, stageDownload
	m.events = make(chan tea.Msg, 1)

	id, events := m.item.ID, m.events
	go func() {
		err := iarchive.Download(ctx, id, f, dest, func(done, total int64) {
			select {
			case events <- progressMsg{done: done, total: total}:
			default: // a interface ainda não leu o anterior; este pode ser pulado
			}
		})
		events <- downloadedMsg{path: dest, err: err}
	}()
	return m.waitDownload()
}

func (m *catalogModel) waitDownload() tea.Cmd {
	events := m.events
	return func() tea.Msg { return <-events }
}

func (m *catalogModel) receiveDownload(msg downloadedMsg) tea.Cmd {
	m.cancel()
	if m.quitting {
		return tea.Quit
	}
	if msg.err == nil {
		m.chosen = msg.path
		return tea.Quit
	}

	m.status = "falha no download: " + msg.err.Error()
	if errors.Is(msg.err, context.Canceled) {
		m.status = "download cancelado"
	}
	m.stage = m.back
	return nil
}

func (m *catalogModel) listRows() int { return max(1, m.height-catalogChrome) }

func (m *catalogModel) View() string {
	if m.width == 0 {
		return "carregando..."
	}

	var body []string
	switch m.stage {
	case stageItems:
		body = m.itemsMenu.view(m.listRows(), len(m.items), m.pal, func(i int) (string, string) {
			it := m.items[i]
			var info []string
			for _, s := range []string{it.Year, it.Creator} {
				if s != "" {
					info = append(info, s)
				}
			}
			if it.Size > 0 {
				info = append(info, formatSize(it.Size))
			}
			return it.Title, strings.Join(info, " · ")
		})
	case stageFiles:
		body = m.filesMenu.view(m.listRows(), len(m.files), m.pal, func(i int) (string, string) {
			f := m.files[i]
			return path.Base(f.Name), formatSize(f.Size)
		})
	case stageDownload:
		body = m.downloadView()
	}

	lines := []string{
		lipgloss.NewStyle().Foreground(m.pal.accent).Bold(true).Render("tbook") +
			chromeStyle.Render(" › ") + lipgloss.NewStyle().Bold(true).Render("HQs do Internet Archive"),
		m.searchLine(),
		"",
	}
	for i, line := range body {
		body[i] = lipgloss.NewStyle().MaxWidth(m.width - 2).Render(line)
	}
	lines = append(lines, body...)
	for len(lines) < m.height-1 {
		lines = append(lines, "")
	}
	lines = append(lines, chromeStyle.Render(ansi.Truncate(m.footer(), m.width-2, "…")))

	return lipgloss.NewStyle().PaddingLeft(1).Render(strings.Join(lines, "\n"))
}

func (m *catalogModel) searchLine() string {
	if m.stage == stageSearch {
		return m.input.View()
	}
	line := chromeStyle.Render("busca: ") + m.query
	if m.stage == stageFiles || m.stage == stageDownload {
		line += chromeStyle.Render(" › ") + m.item.Title
	}
	return line
}

func (m *catalogModel) downloadView() []string {
	percent := 0.0
	if m.total > 0 {
		percent = float64(m.done) / float64(m.total)
	}
	size := formatSize(m.done)
	switch {
	case m.done == 0:
		size = "conectando ao Internet Archive..."
	case m.total > 0:
		size += " de " + formatSize(m.total)
	}
	return []string{
		"baixando " + path.Base(m.file.Name),
		"",
		m.bar.ViewAs(percent),
		chromeStyle.Render(size),
	}
}

func (m *catalogModel) footer() string {
	if m.busy != "" {
		return m.spinner.View() + " " + m.busy
	}

	var hints string
	switch m.stage {
	case stageSearch:
		hints = "enter busca · esc sai"
		if len(m.items) > 0 {
			hints = "enter busca · esc volta aos resultados"
		}
	case stageItems:
		hints = fmt.Sprintf("%d resultados · j/k mover · enter abrir · / nova busca · q sair", len(m.items))
	case stageFiles:
		hints = fmt.Sprintf("%d edições · j/k mover · enter baixar e ler · esc voltar", len(m.files))
	case stageDownload:
		hints = "esc cancela"
	}
	if m.status != "" {
		return m.status + " · " + hints
	}
	return hints
}

func formatSize(bytes int64) string {
	const mb = 1 << 20
	if bytes < mb {
		return fmt.Sprintf("%d KB", bytes>>10)
	}
	return fmt.Sprintf("%.1f MB", float64(bytes)/mb)
}

// menu é o cursor de uma lista que rola.
type menu struct{ cursor, offset int }

func (m *menu) move(delta, n, rows int) {
	m.cursor = min(max(0, m.cursor+delta), max(0, n-1))
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+rows {
		m.offset = m.cursor - rows + 1
	}
}

// view mostra cada linha como nome e detalhes, com o cursor em destaque.
func (m menu) view(rows, n int, pal palette, line func(i int) (name, info string)) []string {
	selected := lipgloss.NewStyle().Foreground(pal.accent).Bold(true)
	end := min(n, m.offset+rows)
	out := make([]string, 0, end-m.offset)
	for i := m.offset; i < end; i++ {
		name, info := line(i)
		if info != "" {
			info = chromeStyle.Render("  " + info)
		}
		if i == m.cursor {
			out = append(out, selected.Render("▌ "+name)+info)
		} else {
			out = append(out, "  "+name+info)
		}
	}
	return out
}
