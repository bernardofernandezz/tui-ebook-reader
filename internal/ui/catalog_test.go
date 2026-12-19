package ui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/iarchive"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/store"
	tea "github.com/charmbracelet/bubbletea"
)

func fakeArchive(t *testing.T) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/advancedsearch.php":
			io.WriteString(w, `{"response":{"docs":[
				{"identifier":"colecao","title":"Spirit 1-2"},
				{"identifier":"avulsa","title":"Spirit: Especial"}
			]}}`)
		case "/metadata/colecao":
			io.WriteString(w, `{"files":[
				{"name":"Spirit 2.cbz","format":"Comic Book ZIP","size":"4"},
				{"name":"Spirit 1.cbz","format":"Comic Book ZIP","size":"4"}
			]}`)
		case "/metadata/avulsa":
			io.WriteString(w, `{"files":[{"name":"x_y_z.cbr","format":"Comic Book RAR","size":"4"}]}`)
		case "/download/colecao/Spirit 2.cbz", "/download/avulsa/x_y_z.cbr":
			io.WriteString(w, "dado")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	old := iarchive.BaseURL
	iarchive.BaseURL = srv.URL
	t.Cleanup(func() { iarchive.BaseURL = old })
}

// drive executa os comandos do catálogo e devolve as respostas ao model.
func drive(m *catalogModel, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			drive(m, c)
		}
	case searchMsg, filesMsg, progressMsg, downloadedMsg:
		_, next := m.Update(msg)
		drive(m, next)
	}
}

func key(m *catalogModel, k string) {
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
	if k == "enter" {
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	}
	_, cmd := m.Update(msg)
	drive(m, cmd)
}

func TestCatalogDownloadsChosenIssue(t *testing.T) {
	fakeArchive(t)
	lib := t.TempDir()

	m := newCatalogModel("spirit", &store.Config{LibraryDir: lib})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	drive(m, m.Init())
	if m.stage != stageItems || len(m.items) != 2 {
		t.Fatalf("depois da busca: etapa %d, %d itens", m.stage, len(m.items))
	}

	key(m, "enter")
	if m.stage != stageFiles || m.files[0].Name != "Spirit 1.cbz" {
		t.Fatalf("item com várias edições deveria listar em ordem: etapa %d, %+v", m.stage, m.files)
	}

	key(m, "j")
	key(m, "enter")
	want := filepath.Join(lib, "Spirit 2.cbz")
	if m.chosen != want {
		t.Fatalf("escolhido = %q, quer %q (status %q)", m.chosen, want, m.status)
	}
	if data, _ := os.ReadFile(want); string(data) != "dado" {
		t.Fatal("arquivo não foi baixado")
	}
}

func TestCatalogSingleIssueUsesItemTitle(t *testing.T) {
	fakeArchive(t)
	lib := t.TempDir()

	m := newCatalogModel("spirit", &store.Config{LibraryDir: lib})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	drive(m, m.Init())
	key(m, "j")
	key(m, "enter")

	if want := filepath.Join(lib, "Spirit - Especial.cbr"); m.chosen != want {
		t.Fatalf("escolhido = %q, quer %q", m.chosen, want)
	}
}

func TestCatalogOpensExistingFileWithoutDownloading(t *testing.T) {
	fakeArchive(t)
	lib := t.TempDir()
	existing := filepath.Join(lib, "Spirit 1.cbz")
	os.WriteFile(existing, []byte("já tenho"), 0o644)

	m := newCatalogModel("spirit", &store.Config{LibraryDir: lib})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	drive(m, m.Init())
	key(m, "enter")
	key(m, "enter")

	if m.chosen != existing {
		t.Fatalf("escolhido = %q, quer %q", m.chosen, existing)
	}
	if data, _ := os.ReadFile(existing); string(data) != "já tenho" {
		t.Fatal("o arquivo existente não deveria ser sobrescrito")
	}
}

func TestCatalogExplainsLooseResults(t *testing.T) {
	m := newCatalogModel("guerra infinita", &store.Config{LibraryDir: t.TempDir()})

	m.receiveSearch(searchMsg{items: []iarchive.Item{{ID: "x", Title: "X"}}, byTitle: false})
	if m.stage != stageItems || !strings.Contains(m.status, "outros campos") {
		t.Fatalf("estágio %v, status %q", m.stage, m.status)
	}

	m.receiveSearch(searchMsg{items: []iarchive.Item{{ID: "x", Title: "X"}}, byTitle: true})
	if m.status != "" {
		t.Fatalf("busca pelo título não deveria ter aviso: %q", m.status)
	}

	m.receiveSearch(searchMsg{})
	if m.stage != stageSearch || !strings.Contains(m.status, "título original") {
		t.Fatalf("sem resultados: estágio %v, status %q", m.stage, m.status)
	}
}
