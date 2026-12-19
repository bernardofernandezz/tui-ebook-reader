package ui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/comic"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/core"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/store"
	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	comicChrome = 2 // cabeçalho + rodapé
	resizeDelay = 150 * time.Millisecond
)

// comicModel lê uma HQ página a página. Cada página é decodificada e
// desenhada fora da goroutine da interface; as vizinhas ficam prontas antes
// de o leitor pedir, então virar a página não espera nada.
type comicModel struct {
	session *core.Session[*comic.Comic]
	cfg     *store.Config
	painter *painter
	fit     fitMode
	cell    cellSize

	// gen muda a cada mudança de layout: páginas desenhadas para o layout
	// anterior chegam com outro gen e são descartadas
	gen     int
	pics    map[int]picture
	pending map[pageKey]bool

	clear screenClear

	scroll  int
	resume  int // percentual de rolagem a restaurar na primeira página
	err     error
	input   textinput.Model
	jumping bool

	width, height int
}

type pageKey struct{ page, gen int }

type pageMsg struct {
	pageKey
	pic picture
	err error
}

type relayoutMsg struct{ gen int }

func newComicModel(session *core.Session[*comic.Comic], cfg *store.Config) *comicModel {
	m := &comicModel{
		session: session,
		cfg:     cfg,
		painter: newPainter(detectProtocol(cfg.Graphics, os.Getenv, probeSixel)),
		pics:    map[int]picture{},
		pending: map[pageKey]bool{},
	}
	if cfg.ComicFit == "width" {
		m.fit = fitWidth
	}
	if pos := session.Position(); pos.Chapter == session.Index() {
		m.resume = pos.Percent
	}

	m.input = textinput.New()
	m.input.Prompt = "ir para a página: "
	m.input.CharLimit = 5
	m.input.Cursor.SetMode(cursor.CursorStatic)
	return m
}

func (m *comicModel) Init() tea.Cmd { return nil }

func (m *comicModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		first := m.width == 0
		m.width, m.height = msg.Width, msg.Height
		m.relayout()
		if first {
			cmd = m.load(m.session.Index())
		} else {
			gen := m.gen
			cmd = tea.Tick(resizeDelay, func(time.Time) tea.Msg { return relayoutMsg{gen} })
		}

	case relayoutMsg:
		if msg.gen == m.gen {
			cmd = m.load(m.session.Index())
		}

	case pageMsg:
		cmd = m.receive(msg)

	case screenClearedMsg:
		m.clear.cleared()

	case tea.KeyMsg:
		if m.jumping {
			cmd = m.updateJump(msg)
			break
		}
		cmd = m.handleKey(msg)
	}
	return m, tea.Batch(cmd, m.clear.update(m.painter.proto, m.pics[m.session.Index()]))
}

func (m *comicModel) handleKey(msg tea.KeyMsg) tea.Cmd {
	page := m.session.Index()
	switch msg.String() {
	case "q", "ctrl+c", "esc":
		return tea.Quit
	case "right", "l", "n", "pgdown":
		return m.goTo(page + 1)
	case "left", "h", "p", "pgup":
		return m.goTo(page - 1)
	case " ":
		return m.pageDown()
	case "backspace":
		return m.pageUp()
	case "down", "j":
		m.scrollBy(m.step())
	case "up", "k":
		m.scrollBy(-m.step())
	case "home", "g":
		return m.goTo(0)
	case "end", "G":
		return m.goTo(m.doc().Len() - 1)
	case "z":
		return m.toggleFit()
	case ":":
		m.jumping = true
		m.input.SetValue("")
		return m.input.Focus()
	}
	return nil
}

func (m *comicModel) updateJump(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		m.stopJump()
		return nil
	case "enter":
		n, err := strconv.Atoi(m.input.Value())
		m.stopJump()
		if err != nil {
			return nil
		}
		return m.goTo(min(max(n, 1), m.doc().Len()) - 1)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return cmd
}

func (m *comicModel) stopJump() {
	m.jumping = false
	m.input.Blur()
}

func (m *comicModel) doc() *comic.Comic { return m.session.Doc() }

func (m *comicModel) areaRows() int { return max(1, m.height-comicChrome) }

func (m *comicModel) layout() layout {
	return layout{fit: m.fit, cols: max(1, m.width), rows: m.areaRows(), cell: m.cell}
}

// relayout invalida tudo o que foi desenhado para o tamanho anterior.
func (m *comicModel) relayout() {
	m.gen++
	m.cell = terminalCellSize()
	m.releaseAll()
}

func (m *comicModel) releaseAll() {
	for page, pic := range m.pics {
		pic.release()
		delete(m.pics, page)
	}
	clear(m.pending)
}

// load pede a página em segundo plano, se ela ainda não estiver pronta.
func (m *comicModel) load(page int) tea.Cmd {
	key := pageKey{page: page, gen: m.gen}
	if page < 0 || page >= m.doc().Len() || m.pics[page] != nil || m.pending[key] {
		return nil
	}
	m.pending[key] = true

	doc, painter, l := m.doc(), m.painter, m.layout()
	return func() tea.Msg {
		img, err := doc.Page(page)
		if err != nil {
			return pageMsg{pageKey: key, err: err}
		}
		pic, err := painter.paint(img, l)
		return pageMsg{pageKey: key, pic: pic, err: err}
	}
}

func (m *comicModel) receive(msg pageMsg) tea.Cmd {
	delete(m.pending, msg.pageKey)
	if msg.gen != m.gen || !m.wanted(msg.page) {
		if msg.pic != nil {
			msg.pic.release()
		}
		return nil
	}
	if msg.err != nil {
		if msg.page == m.session.Index() {
			m.err = msg.err
		}
		return nil
	}

	m.pics[msg.page] = msg.pic
	if msg.page != m.session.Index() {
		return nil
	}
	if m.resume > 0 {
		m.scroll = m.resume * m.maxScroll() / 100
		m.resume = 0
	}
	m.clampScroll()
	return m.prefetch()
}

// wanted diz se a página está perto o bastante da atual para ficar na memória.
func (m *comicModel) wanted(page int) bool {
	cur := m.session.Index()
	return page >= cur-1 && page <= cur+2
}

func (m *comicModel) prefetch() tea.Cmd {
	cur := m.session.Index()
	return tea.Batch(m.load(cur+1), m.load(cur+2), m.load(cur-1))
}

func (m *comicModel) evict() {
	for page, pic := range m.pics {
		if !m.wanted(page) {
			pic.release()
			delete(m.pics, page)
		}
	}
}

func (m *comicModel) goTo(page int) tea.Cmd {
	return m.goToAt(page, 0)
}

// goToAt abre a página com a rolagem em scroll; um valor além do fim (como
// maxCells) abre a página já no fim.
func (m *comicModel) goToAt(page, scroll int) tea.Cmd {
	if page == m.session.Index() || !m.session.GoTo(page) {
		return nil
	}
	m.err = nil
	m.scroll = scroll
	m.evict()
	m.saveProgress()

	if m.pics[page] == nil {
		return m.load(page)
	}
	m.clampScroll()
	return m.prefetch()
}

// pageDown rola uma tela; no fim da página, vira para a próxima.
func (m *comicModel) pageDown() tea.Cmd {
	if m.scroll < m.maxScroll() {
		m.scrollBy(m.areaRows() - 1)
		return nil
	}
	return m.goTo(m.session.Index() + 1)
}

// pageUp rola uma tela para cima; no topo, volta para o fim da anterior.
func (m *comicModel) pageUp() tea.Cmd {
	if m.scroll > 0 {
		m.scrollBy(-(m.areaRows() - 1))
		return nil
	}
	return m.goToAt(m.session.Index()-1, maxCells)
}

func (m *comicModel) step() int { return max(1, m.areaRows()/8) }

func (m *comicModel) scrollBy(delta int) {
	m.scroll += delta
	m.clampScroll()
}

func (m *comicModel) clampScroll() {
	m.scroll = min(max(0, m.scroll), m.maxScroll())
}

func (m *comicModel) maxScroll() int {
	pic := m.pics[m.session.Index()]
	if pic == nil {
		return 0
	}
	_, rows := pic.size()
	return max(0, rows-m.areaRows())
}

func (m *comicModel) toggleFit() tea.Cmd {
	if m.fit == fitPage {
		m.fit, m.cfg.ComicFit = fitWidth, "width"
	} else {
		m.fit, m.cfg.ComicFit = fitPage, "page"
	}
	_ = m.cfg.Save()

	m.relayout()
	m.scroll = 0
	return m.load(m.session.Index())
}

func (m *comicModel) percent() int {
	if limit := m.maxScroll(); limit > 0 {
		return m.scroll * 100 / limit
	}
	return 0
}

func (m *comicModel) saveProgress() {
	m.session.UpdateProgress(m.percent())
	_ = m.session.Save()
}

func (m *comicModel) View() string {
	if m.width == 0 {
		return "carregando..."
	}

	area := m.areaRows()
	body, placements := m.body(area)
	for len(body) < area {
		body = append(body, "")
	}

	screen := strings.Join([]string{
		lipgloss.PlaceHorizontal(m.width, lipgloss.Center, chromeStyle.Render(m.header())),
		strings.Join(body, "\n"),
		lipgloss.PlaceHorizontal(m.width, lipgloss.Center, chromeStyle.Render(m.footer())),
	}, "\n")
	return paintPixels(screen, m.width, placements)
}

// body monta a área da página, centralizada; as coordenadas dos pixels
// contam a linha do cabeçalho.
func (m *comicModel) body(area int) ([]string, []placement) {
	if m.clear.busy() {
		return nil, nil
	}
	pic := m.pics[m.session.Index()]
	if pic == nil {
		text := "carregando página..."
		if m.err != nil {
			text = m.err.Error()
		}
		lines := make([]string, area/2, area)
		return append(lines, lipgloss.PlaceHorizontal(m.width, lipgloss.Center, chromeStyle.Render(text))), nil
	}

	cols, rows := pic.size()
	top := max(0, (area-rows)/2)
	left := max(0, (m.width-cols)/2)
	pad := strings.Repeat(" ", left)

	lines := make([]string, top, area)
	for _, line := range pic.lines(m.scroll, area) {
		lines = append(lines, pad+line)
	}
	visible := len(lines) - top
	return lines, []placement{{x: left, y: 1 + top, rows: visible, seq: pic.pixels(m.scroll, area)}}
}

func (m *comicModel) header() string {
	if writer := m.doc().Writer; writer != "" {
		return m.doc().Title + " · " + writer
	}
	return m.doc().Title
}

func (m *comicModel) footer() string {
	if m.jumping {
		return m.input.View() + "   enter abre · esc cancela"
	}

	page, total := m.session.Index()+1, m.doc().Len()
	status := fmt.Sprintf("página %d/%d · %s", page, total, progressBar(float64(page)/float64(total), barWidth))

	fit := "página"
	if m.fit == fitWidth {
		fit = "largura"
	}
	hints := "←/→ virar · espaço avançar · z ajuste: " + fit + " · : ir para · q sair"
	if m.maxScroll() > 0 {
		hints = "j/k rolar · " + hints
	}

	if full := status + " · " + hints; lipgloss.Width(full) <= m.width {
		return full
	}
	return status + " · q sair"
}

// RunComic abre o leitor de HQ e grava posição e tempo de leitura ao sair.
func RunComic(session *core.Session[*comic.Comic], cfg *store.Config) error {
	m := newComicModel(session, cfg)
	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()

	m.painter.close()
	m.session.UpdateProgress(m.percent())
	if closeErr := session.Close(); err == nil {
		err = closeErr
	}
	return err
}
