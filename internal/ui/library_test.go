package ui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/store"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func testShelf(t *testing.T, paths ...string) *libraryModel {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg := &store.Config{Theme: "dark", Graphics: "blocks", LibraryDir: t.TempDir()}
	m := newLibraryModel(paths, cfg, &store.State{Books: map[string]*store.BookState{}})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	return m
}

func titles(cards []*card) string {
	var names []string
	for _, c := range cards {
		names = append(names, c.item.Title)
	}
	return strings.Join(names, ",")
}

func runeKey(r rune) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}} }

func TestShelfGridMove(t *testing.T) {
	m := testShelf(t, "a.epub", "b.epub", "c.epub", "d.epub", "e.epub", "f.epub", "g.epub")
	perRow := m.perRow()
	if perRow < 2 {
		t.Fatalf("perRow = %d em 100 colunas", perRow)
	}

	m.handleKey(tea.KeyMsg{Type: tea.KeyRight})
	if m.cursor != 1 {
		t.Fatalf("→: cursor %d, quer 1", m.cursor)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyDown})
	if want := min(1+perRow, 6); m.cursor != want {
		t.Fatalf("↓: cursor %d, quer %d", m.cursor, want)
	}
	m.handleKey(runeKey('G'))
	if m.cursor != 6 {
		t.Fatalf("G: cursor %d, quer 6", m.cursor)
	}
	if row := 6 / perRow; m.offset > row || row >= m.offset+m.visibleRows() {
		t.Fatalf("linha do cursor %d fora da tela (offset %d, %d linhas)", row, m.offset, m.visibleRows())
	}
	m.handleKey(runeKey('g'))
	if m.cursor != 0 || m.offset != 0 {
		t.Fatalf("g: cursor %d offset %d, quer 0 0", m.cursor, m.offset)
	}
}

func TestShelfTabsQueryAndSort(t *testing.T) {
	m := testShelf(t, "zorro.cbz", "alice.epub", "batman ano um.cbr", "dom casmurro.epub")

	if got := titles(m.view); got != "alice,batman ano um,dom casmurro,zorro" {
		t.Fatalf("ordem inicial: %s", got)
	}

	m.handleKey(tea.KeyMsg{Type: tea.KeyTab})
	if got := titles(m.view); got != "alice,dom casmurro" {
		t.Fatalf("aba Livros: %s", got)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyTab})
	if got := titles(m.view); got != "batman ano um,zorro" {
		t.Fatalf("aba HQs: %s", got)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyTab})

	m.handleKey(runeKey('/'))
	for _, r := range "ANO" {
		m.Update(runeKey(r))
	}
	if got := titles(m.view); got != "batman ano um" {
		t.Fatalf("busca \"ANO\": %s", got)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.filtering || m.query != "" || len(m.view) != 4 {
		t.Fatalf("esc não limpou a busca: filtering=%v query=%q view=%d", m.filtering, m.query, len(m.view))
	}

	now := time.Now()
	for path, b := range map[string]*store.BookState{
		"zorro.cbz":         {Position: store.Position{Chapter: 9, Total: 10}, LastRead: now.Add(-time.Hour)},
		"dom casmurro.epub": {Position: store.Position{Chapter: 0, Percent: 50, Total: 10}, LastRead: now},
	} {
		abs, _ := filepath.Abs(path)
		m.st.Books[abs] = b
	}
	m.refresh()
	if got := titles(m.view); got != "dom casmurro,zorro,alice,batman ano um" {
		t.Fatalf("recentes: %s", got)
	}

	m.handleKey(runeKey('s'))
	if got := titles(m.view); got != "alice,batman ano um,dom casmurro,zorro" {
		t.Fatalf("título: %s", got)
	}
	m.handleKey(runeKey('s'))
	if got := titles(m.view); got != "zorro,dom casmurro,alice,batman ano um" {
		t.Fatalf("progresso: %s", got)
	}
	if m.cfg.LibrarySort != "progresso" {
		t.Fatalf("ordem não foi gravada no config: %q", m.cfg.LibrarySort)
	}
}

func TestShelfRefreshKeepsSelection(t *testing.T) {
	m := testShelf(t, "a.epub", "b.epub", "c.epub")
	m.cursor = 2 // c
	m.cards[2].item.Title = "0 primeiro"
	m.refresh()
	if c := m.selected(); c == nil || c.path != "c.epub" || m.cursor != 0 {
		t.Fatalf("seleção perdida: cursor %d", m.cursor)
	}
}

func TestShelfFocus(t *testing.T) {
	m := testShelf(t, "a.epub", "b.cbz", "c.epub")
	m.tab = tabBooks
	m.refresh()

	m.focus("c.epub")
	if c := m.selected(); c == nil || c.path != "c.epub" || m.tab != tabBooks {
		t.Fatalf("foco na mesma aba: %+v, aba %v", c, m.tab)
	}
	m.focus("b.cbz")
	if c := m.selected(); c == nil || c.path != "b.cbz" || m.tab != tabAll {
		t.Fatalf("foco fora da aba: %+v, aba %v", c, m.tab)
	}
}

func TestShelfActions(t *testing.T) {
	m := testShelf(t, "a.epub")
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil || m.choice != (LibraryChoice{Action: LibraryOpen, Path: "a.epub"}) {
		t.Fatalf("enter: %+v", m.choice)
	}

	m = testShelf(t, "a.epub")
	m.Update(runeKey('c'))
	if m.choice.Action != LibraryCatalog {
		t.Fatalf("c: %+v", m.choice)
	}
}

func TestShelfViewFitsScreen(t *testing.T) {
	for _, paths := range [][]string{nil, {"um livro com um título bem comprido.epub", "hq.cbz", "outro.epub"}} {
		m := testShelf(t, paths...)
		for _, size := range []tea.WindowSizeMsg{{Width: 100, Height: 40}, {Width: 30, Height: 12}} {
			m.Update(size)
			lines := strings.Split(m.View(), "\n")
			if len(lines) != size.Height {
				t.Errorf("%d itens em %dx%d: %d linhas", len(paths), size.Width, size.Height, len(lines))
			}
			for i, line := range lines {
				if w := lipgloss.Width(line); w > size.Width {
					t.Errorf("%d itens em %dx%d: linha %d com %d colunas", len(paths), size.Width, size.Height, i, w)
				}
			}
		}
	}
}

func TestGeneratedCover(t *testing.T) {
	lines := generatedCover("Batman: Ano Um, edição definitiva", "Frank Miller", true, 18, 14)
	if len(lines) != 14 {
		t.Fatalf("%d linhas, quer 14", len(lines))
	}
	for i, line := range lines {
		if w := lipgloss.Width(line); w != 18 {
			t.Errorf("linha %d com %d colunas, quer 18", i, w)
		}
	}
}

func TestSinceText(t *testing.T) {
	now := time.Date(2026, 3, 10, 9, 0, 0, 0, time.Local)
	cases := map[time.Time]string{
		now.Add(-time.Hour):                            "hoje",
		now.Add(-10 * time.Hour):                       "ontem",
		now.AddDate(0, 0, -3):                          "há 3 dias",
		now.AddDate(0, 0, -8):                          "há 1 semana",
		now.AddDate(0, 0, -30):                         "há 4 semanas",
		time.Date(2025, 12, 1, 0, 0, 0, 0, time.Local): "em 01/12/2025",
	}
	for when, want := range cases {
		if got := sinceText(when, now); got != want {
			t.Errorf("sinceText(%v) = %q, quer %q", when, got, want)
		}
	}
}

func TestReadPercent(t *testing.T) {
	cases := []struct {
		path string
		pos  store.Position
		want int
	}{
		{"livro.epub", store.Position{Percent: 42}, 42},
		{"livro.epub", store.Position{Chapter: 1, Percent: 50, Total: 4}, 37},
		{"livro.epub", store.Position{Chapter: 3, Percent: 100, Total: 4}, 100},
		{"hq.cbz", store.Position{Chapter: 9, Total: 10}, 100},
		{"hq.cbr", store.Position{Chapter: 0, Total: 40}, 2},
	}
	for _, c := range cases {
		if got := readPercent(c.path, c.pos); got != c.want {
			t.Errorf("readPercent(%s, %+v) = %d, quer %d", c.path, c.pos, got, c.want)
		}
	}
}
