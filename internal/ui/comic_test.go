package ui

import (
	"archive/zip"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/comic"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/core"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/store"
	tea "github.com/charmbracelet/bubbletea"
)

// fakeComic cria uma HQ com pages páginas de w×h pixels.
func fakeComic(t *testing.T, pages, w, h int) *comic.Comic {
	t.Helper()
	file := filepath.Join(t.TempDir(), "hq.cbz")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for i := range pages {
		pw, _ := zw.Create(fmt.Sprintf("%03d.png", i+1))
		png.Encode(pw, image.NewRGBA(image.Rect(0, 0, w, h)))
	}
	zw.Close()
	f.Close()

	c, err := comic.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func newTestComicModel(t *testing.T, c *comic.Comic, fit string) *comicModel {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg := &store.Config{Graphics: "blocks", ComicFit: fit}
	st := &store.State{Books: map[string]*store.BookState{}}
	return newComicModel(core.New(c, st), cfg)
}

// run executa o comando como o Bubble Tea faria, devolvendo ao model só as
// mensagens de página (timers e limpeza de tela não interessam aqui).
func run(m tea.Model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			run(m, c)
		}
	case pageMsg:
		_, next := m.Update(msg)
		run(m, next)
	}
}

func press(m *comicModel, key string) {
	var msg tea.KeyMsg
	switch key {
	case "right":
		msg = tea.KeyMsg{Type: tea.KeyRight}
	case "left":
		msg = tea.KeyMsg{Type: tea.KeyLeft}
	case "space":
		msg = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	}
	_, cmd := m.Update(msg)
	run(m, cmd)
}

func TestComicPrefetchesNeighbours(t *testing.T) {
	m := newTestComicModel(t, fakeComic(t, 6, 20, 30), "page")
	_, cmd := m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	run(m, cmd)

	if len(m.pics) != 3 || m.pics[0] == nil || m.pics[1] == nil || m.pics[2] == nil {
		t.Fatalf("depois de abrir, quer páginas 0, 1 e 2 prontas; tem %v", keys(m.pics))
	}

	press(m, "right")
	press(m, "right")
	press(m, "right")
	if m.session.Index() != 3 {
		t.Fatalf("página = %d, quer 3", m.session.Index())
	}
	for page := range m.pics {
		if page < 2 || page > 5 {
			t.Fatalf("página %d deveria ter sido descartada; tem %v", page, keys(m.pics))
		}
	}

	press(m, "right")
	press(m, "right")
	press(m, "right")
	if m.session.Index() != 5 {
		t.Fatalf("não deveria passar da última página: %d", m.session.Index())
	}
}

func TestComicJumpToPage(t *testing.T) {
	m := newTestComicModel(t, fakeComic(t, 12, 20, 30), "page")
	_, cmd := m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	run(m, cmd)

	press(m, ":")
	press(m, "9")
	press(m, "enter")
	if m.session.Index() != 8 || m.pics[8] == nil {
		t.Fatalf("página = %d, quer 8 desenhada", m.session.Index())
	}

	press(m, ":")
	press(m, "99")
	press(m, "enter")
	if m.session.Index() != 11 {
		t.Fatalf("número além do fim deveria ir para a última: %d", m.session.Index())
	}
}

func TestComicFitWidthScrollsBeforeTurning(t *testing.T) {
	m := newTestComicModel(t, fakeComic(t, 3, 20, 60), "width")
	_, cmd := m.Update(tea.WindowSizeMsg{Width: 40, Height: 12})
	run(m, cmd)

	if m.maxScroll() == 0 {
		t.Fatal("no ajuste de largura a página alta deveria rolar")
	}

	for m.scroll < m.maxScroll() {
		press(m, "space")
		if m.session.Index() != 0 {
			t.Fatal("espaço não deveria virar a página antes do fim")
		}
	}
	press(m, "space")
	if m.session.Index() != 1 || m.scroll != 0 {
		t.Fatalf("no fim da página, espaço vira para o topo da próxima: página %d, rolagem %d", m.session.Index(), m.scroll)
	}

	press(m, "backspace")
	if m.session.Index() != 0 || m.scroll != m.maxScroll() {
		t.Fatalf("voltar deveria abrir o fim da página anterior: página %d, rolagem %d", m.session.Index(), m.scroll)
	}
}

func TestComicDiscardsPagesFromOldLayout(t *testing.T) {
	m := newTestComicModel(t, fakeComic(t, 3, 20, 30), "page")
	_, cmd := m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	stale := cmd // a página 0 desenhada para 60×20

	m.Update(tea.WindowSizeMsg{Width: 30, Height: 10})
	run(m, stale)
	if len(m.pics) != 0 {
		t.Fatalf("página desenhada para o tamanho antigo não deveria ser usada: %v", keys(m.pics))
	}
}

func keys(m map[int]picture) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
