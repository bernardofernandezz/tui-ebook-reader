package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/comic"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/natsort"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/shelf"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/store"
	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// LibraryAction é o que o usuário escolheu fazer ao sair da estante.
type LibraryAction int

const (
	LibraryQuit LibraryAction = iota
	LibraryOpen
	LibraryCatalog
)

type LibraryChoice struct {
	Action LibraryAction
	Path   string      // em LibraryOpen
	Resume LibraryOpts // para reabrir a estante como estava
}

type shelfTab int

const (
	tabAll shelfTab = iota
	tabBooks
	tabComics
)

var tabNames = []string{"Tudo", "Livros", "HQs"}

var sortModes = []string{"recentes", "título", "progresso"}

const (
	shelfChrome = 6 // cabeçalho, espaço, espaço, detalhes (2) e rodapé
	cardGap     = 3
	cardText    = 4 // barra de seleção, título, autor, progresso
	maxCover    = 18
	minCover    = 8
	maxLoading  = 3
)

// libraryModel é a estante: capas em grade, filtros por tipo, busca e
// ordenação. Metadados e capas chegam em segundo plano, primeiro os dos
// cards visíveis, e cada capa é desenhada no protocolo do terminal.
type libraryModel struct {
	cfg     *store.Config
	st      *store.State
	painter *painter
	pal     palette
	cell    cellSize

	cards  []*card
	view   []*card // cards da aba e da busca, na ordem escolhida
	cursor int
	offset int // primeira linha da grade na tela

	tab       shelfTab
	sort      int
	query     string
	filter    textinput.Model
	filtering bool

	loading int
	gen     int
	pics    map[string]picture
	painted map[coverKey]bool
	clear   screenClear

	choice LibraryChoice
	status string
	width  int
	height int
}

type card struct {
	path    string // como veio da lista
	key     string // caminho absoluto, a chave do state
	comic   bool
	item    shelf.Item
	loaded  bool
	loading bool
	err     error
}

type coverKey struct {
	path string
	gen  int
}

type loadedMsg struct {
	card *card
	item shelf.Item
	err  error
}

type coverMsg struct {
	coverKey
	pic picture
	err error
}

// LibraryOpts ajusta a estante ao voltar do leitor ou da busca de HQs.
type LibraryOpts struct {
	Focus  string // arquivo onde o cursor começa
	Notice string // aviso no rodapé, como um erro ao abrir o último arquivo

	tab   shelfTab
	query string
}

func RunLibrary(paths []string, cfg *store.Config, st *store.State, opts LibraryOpts) (LibraryChoice, error) {
	m := newLibraryModel(paths, cfg, st)
	m.tab, m.query = opts.tab, opts.query
	m.refresh()
	m.focus(opts.Focus)
	m.status = opts.Notice

	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	m.painter.close()
	m.choice.Resume = LibraryOpts{tab: m.tab, query: m.query}
	return m.choice, err
}

func newLibraryModel(paths []string, cfg *store.Config, st *store.State) *libraryModel {
	m := &libraryModel{
		cfg:     cfg,
		st:      st,
		painter: newPainter(detectProtocol(cfg.Graphics, os.Getenv, probeSixel)),
		pal:     paletteFor(cfg.Theme),
		cell:    fallbackCell,
		sort:    max(0, slices.Index(sortModes, cfg.LibrarySort)),
		pics:    map[string]picture{},
		painted: map[coverKey]bool{},
	}
	for _, path := range paths {
		key, err := filepath.Abs(path)
		if err != nil {
			key = path
		}
		m.cards = append(m.cards, &card{
			path:  path,
			key:   key,
			comic: comic.IsComic(path),
			item:  shelf.Item{Path: path, Title: shelf.FallbackTitle(path)},
		})
	}

	m.filter = textinput.New()
	m.filter.Prompt = "buscar: "
	m.filter.Placeholder = "título ou autor"
	m.filter.CharLimit = 60
	m.filter.Cursor.SetMode(cursor.CursorStatic)

	m.refresh()
	return m
}

// focus põe o cursor no arquivo; se a aba ou a busca o escondem, mostra
// tudo.
func (m *libraryModel) focus(path string) {
	if path == "" {
		return
	}
	key, err := filepath.Abs(path)
	if err != nil {
		return
	}
	find := func() bool {
		i := slices.IndexFunc(m.view, func(c *card) bool { return c.key == key })
		if i >= 0 {
			m.cursor = i
			m.scroll()
		}
		return i >= 0
	}
	if !find() && (m.tab != tabAll || m.query != "") {
		m.tab, m.query = tabAll, ""
		m.refresh()
		find()
	}
}

func (m *libraryModel) Init() tea.Cmd { return m.loadNext() }

func (m *libraryModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		first := m.width == 0
		m.width, m.height = msg.Width, msg.Height
		m.relayout()
		if first {
			cmd = m.paintVisible()
		} else {
			gen := m.gen
			cmd = tea.Tick(resizeDelay, func(time.Time) tea.Msg { return relayoutMsg{gen} })
		}

	case relayoutMsg:
		if msg.gen == m.gen {
			cmd = m.paintVisible()
		}

	case loadedMsg:
		cmd = m.receiveItem(msg)

	case coverMsg:
		m.receiveCover(msg)

	case screenClearedMsg:
		m.clear.cleared()

	case tea.KeyMsg:
		if m.filtering {
			cmd = m.updateFilter(msg)
		} else {
			cmd = m.handleKey(msg)
		}
	}
	return m, tea.Batch(cmd, m.clear.update(m.painter.proto, m.frame()))
}

func (m *libraryModel) handleKey(msg tea.KeyMsg) tea.Cmd {
	m.status = ""
	perRow := m.perRow()
	switch msg.String() {
	case "q", "ctrl+c":
		return tea.Quit
	case "esc":
		if m.query == "" {
			return tea.Quit
		}
		m.setQuery("")
	case "right", "l":
		m.move(1)
	case "left", "h":
		m.move(-1)
	case "down", "j":
		m.move(perRow)
	case "up", "k":
		m.move(-perRow)
	case "pgdown", " ":
		m.move(perRow * m.visibleRows())
	case "pgup":
		m.move(-perRow * m.visibleRows())
	case "home", "g":
		m.move(-len(m.view))
	case "end", "G":
		m.move(len(m.view))
	case "tab":
		m.tab = (m.tab + 1) % shelfTab(len(tabNames))
		m.refresh()
	case "shift+tab":
		m.tab = (m.tab + shelfTab(len(tabNames)) - 1) % shelfTab(len(tabNames))
		m.refresh()
	case "s":
		m.sort = (m.sort + 1) % len(sortModes)
		m.cfg.LibrarySort = sortModes[m.sort]
		_ = m.cfg.Save()
		m.refresh()
	case "/":
		m.filtering = true
		m.filter.SetValue(m.query)
		m.filter.CursorEnd()
		return m.filter.Focus()
	case "c":
		m.choice = LibraryChoice{Action: LibraryCatalog}
		return tea.Quit
	case "enter":
		return m.open()
	default:
		return nil
	}
	return m.paintVisible()
}

func (m *libraryModel) updateFilter(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		m.filtering = false
		m.filter.Blur()
		m.setQuery("")
		return m.paintVisible()
	case "enter", "down", "up":
		m.filtering = false
		m.filter.Blur()
		return nil
	}
	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	if q := strings.TrimSpace(m.filter.Value()); q != m.query {
		m.setQuery(q)
		return tea.Batch(cmd, m.paintVisible())
	}
	return cmd
}

func (m *libraryModel) setQuery(q string) {
	m.query = q
	m.refresh()
}

func (m *libraryModel) open() tea.Cmd {
	c := m.selected()
	if c == nil {
		return nil
	}
	if c.err != nil {
		m.status = "não foi possível abrir: " + c.err.Error()
		return nil
	}
	m.choice = LibraryChoice{Action: LibraryOpen, Path: c.path}
	return tea.Quit
}

func (m *libraryModel) selected() *card {
	if m.cursor < 0 || m.cursor >= len(m.view) {
		return nil
	}
	return m.view[m.cursor]
}

func (m *libraryModel) move(delta int) {
	if len(m.view) == 0 {
		return
	}
	m.cursor = min(max(0, m.cursor+delta), len(m.view)-1)
	m.scroll()
}

// scroll mantém a linha do cursor dentro das linhas visíveis.
func (m *libraryModel) scroll() {
	row, rows := m.cursor/m.perRow(), m.visibleRows()
	if row < m.offset {
		m.offset = row
	}
	if row >= m.offset+rows {
		m.offset = row - rows + 1
	}
	lastRow := (len(m.view) - 1) / m.perRow()
	m.offset = max(0, min(m.offset, lastRow-rows+1))
}

// refresh refaz a lista visível (aba, busca e ordem) mantendo o cursor no
// mesmo card; se ele saiu da lista, o cursor volta ao primeiro.
func (m *libraryModel) refresh() {
	sel := m.selected()

	m.view = m.view[:0]
	for _, c := range m.cards {
		if m.inTab(c) && m.matches(c) {
			m.view = append(m.view, c)
		}
	}
	slices.SortStableFunc(m.view, m.compare)

	m.cursor = max(0, slices.Index(m.view, sel))
	m.scroll()
}

func (m *libraryModel) inTab(c *card) bool {
	switch m.tab {
	case tabBooks:
		return !c.comic
	case tabComics:
		return c.comic
	}
	return true
}

func (m *libraryModel) matches(c *card) bool {
	if m.query == "" {
		return true
	}
	q := strings.ToLower(m.query)
	return strings.Contains(strings.ToLower(c.item.Title), q) ||
		strings.Contains(strings.ToLower(c.item.Author), q) ||
		strings.Contains(strings.ToLower(filepath.Base(c.path)), q)
}

func (m *libraryModel) compare(a, b *card) int {
	switch sortModes[m.sort] {
	case "recentes":
		ta, tb := m.lastRead(a), m.lastRead(b)
		if !ta.Equal(tb) {
			return tb.Compare(ta)
		}
	case "progresso":
		if pa, pb := m.percent(a), m.percent(b); pa != pb {
			return pb - pa
		}
	}
	ta, tb := strings.ToLower(a.item.Title), strings.ToLower(b.item.Title)
	switch {
	case natsort.Less(ta, tb):
		return -1
	case natsort.Less(tb, ta):
		return 1
	}
	return 0
}

func (m *libraryModel) bookState(c *card) *store.BookState { return m.st.Books[c.key] }

func (m *libraryModel) lastRead(c *card) time.Time {
	if b := m.bookState(c); b != nil {
		return b.LastRead
	}
	return time.Time{}
}

func (m *libraryModel) percent(c *card) int {
	b := m.bookState(c)
	if b == nil {
		return 0
	}
	pos := b.Position
	if pos.Total == 0 && c.comic {
		pos.Total = c.item.Pages // gravado antes de o total existir
	}
	return readPercent(c.path, pos)
}

// readPercent é quanto do documento já foi lido. Na HQ conta a página atual
// como lida; no livro, soma a parte lida do capítulo.
func readPercent(path string, pos store.Position) int {
	switch {
	case pos.Total == 0: // gravado antes de o total existir
		return pos.Percent
	case comic.IsComic(path):
		return (pos.Chapter + 1) * 100 / pos.Total
	default:
		return (pos.Chapter*100 + pos.Percent) / pos.Total
	}
}

// loadNext começa a ler os metadados dos próximos cards, até maxLoading ao
// mesmo tempo, dando preferência aos que estão na tela.
func (m *libraryModel) loadNext() tea.Cmd {
	var cmds []tea.Cmd
	for m.loading < maxLoading {
		c := m.nextToLoad()
		if c == nil {
			break
		}
		c.loading = true
		m.loading++
		cmds = append(cmds, func() tea.Msg {
			item, err := shelf.Load(c.path)
			return loadedMsg{card: c, item: item, err: err}
		})
	}
	return tea.Batch(cmds...)
}

func (m *libraryModel) nextToLoad() *card {
	start := min(m.offset*m.perRow(), len(m.view))
	for _, list := range [][]*card{m.view[start:], m.view[:start], m.cards} {
		for _, c := range list {
			if !c.loaded && !c.loading {
				return c
			}
		}
	}
	return nil
}

func (m *libraryModel) receiveItem(msg loadedMsg) tea.Cmd {
	c := msg.card
	m.loading--
	c.loading, c.loaded, c.err = false, true, msg.err
	if msg.err == nil {
		c.item = msg.item
	}
	m.refresh()
	return tea.Batch(m.loadNext(), m.paintVisible())
}

// coverSize é o tamanho da capa em células: até maxCover colunas, na
// proporção 2:3 de uma capa, encolhendo para caber pelo menos uma linha da
// grade na altura.
func (m *libraryModel) coverSize() (cols, rows int) {
	area := m.height - shelfChrome
	for cols = maxCover; ; cols-- {
		rows = max(1, (cols*m.cell.w*3+m.cell.h)/(2*m.cell.h))
		if cols == minCover || rows+cardText <= area {
			return cols, rows
		}
	}
}

func (m *libraryModel) rowHeight() int {
	_, rows := m.coverSize()
	return rows + cardText + 1
}

func (m *libraryModel) perRow() int {
	cols, _ := m.coverSize()
	return max(1, (m.width-4+cardGap)/(cols+cardGap))
}

func (m *libraryModel) visibleRows() int {
	return max(1, (m.height-shelfChrome+1)/m.rowHeight())
}

// relayout invalida as capas desenhadas para o tamanho anterior.
func (m *libraryModel) relayout() {
	m.gen++
	m.cell = terminalCellSize()
	for path, pic := range m.pics {
		pic.release()
		delete(m.pics, path)
	}
	clear(m.painted)
	m.scroll()
}

// paintVisible desenha as capas das linhas visíveis e da seguinte, para a
// rolagem não mostrar capas em branco.
func (m *libraryModel) paintVisible() tea.Cmd {
	if m.width == 0 {
		return nil
	}
	cols, rows := m.coverSize()
	l := layout{fit: fitPage, cols: cols, rows: rows, cell: m.cell}
	from := m.offset * m.perRow()
	to := min(len(m.view), from+(m.visibleRows()+1)*m.perRow())

	var cmds []tea.Cmd
	for _, c := range m.view[from:to] {
		key := coverKey{path: c.path, gen: m.gen}
		if c.item.Cover == nil || m.pics[c.path] != nil || m.painted[key] {
			continue
		}
		m.painted[key] = true
		img, painter := c.item.Cover, m.painter
		cmds = append(cmds, func() tea.Msg {
			pic, err := painter.paint(img, l)
			return coverMsg{coverKey: key, pic: pic, err: err}
		})
	}
	return tea.Batch(cmds...)
}

func (m *libraryModel) receiveCover(msg coverMsg) {
	if msg.gen != m.gen {
		if msg.pic != nil {
			msg.pic.release()
		}
		return
	}
	if msg.err == nil {
		m.pics[msg.path] = msg.pic
	}
}

// frame identifica o que está na tela: quando muda, o Sixel precisa de uma
// tela limpa.
func (m *libraryModel) frame() any {
	if m.painter.proto != sixelGraphics {
		return nil
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%d %dx%d", m.gen, m.width, m.height)
	for _, c := range m.visibleCards() {
		sb.WriteString("\x00" + c.path)
	}
	return sb.String()
}

func (m *libraryModel) visibleCards() []*card {
	from := min(len(m.view), m.offset*m.perRow())
	to := min(len(m.view), from+m.visibleRows()*m.perRow())
	return m.view[from:to]
}
