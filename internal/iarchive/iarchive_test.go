package iarchive

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fakeArchive(t *testing.T) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/advancedsearch.php":
			q := r.URL.Query().Get("q")
			if !strings.Contains(q, `"Comic Book ZIP"`) {
				t.Errorf("consulta sem o filtro de HQ: %s", q)
			}
			switch {
			case strings.HasPrefix(q, "title:(Batman Year One)"):
				io.WriteString(w, `{"response":{"docs":[
					{"identifier":"spirit","title":"The Spirit","creator":["Will Eisner","Jules Feiffer"],"year":1974,"item_size":123456},
					{"identifier":"sem-titulo"}
				]}}`)
			case strings.HasPrefix(q, "(eisner)"):
				io.WriteString(w, `{"response":{"docs":[{"identifier":"contrato","title":"Um Contrato com Deus"}]}}`)
			default:
				io.WriteString(w, `{"response":{"docs":[]}}`)
			}
		case "/metadata/spirit":
			io.WriteString(w, `{"files":[
				{"name":"Spirit 10.cbr","format":"Comic Book RAR","size":"200"},
				{"name":"capa.jpg","format":"JPEG","size":"5"},
				{"name":"Spirit 2.cbz","format":"Comic Book ZIP","size":"100"}
			]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	old := BaseURL
	BaseURL = srv.URL
	t.Cleanup(func() { BaseURL = old })
}

func TestSearch(t *testing.T) {
	fakeArchive(t)

	items, byTitle, err := Search(context.Background(), "Batman: Year One")
	if err != nil || !byTitle {
		t.Fatalf("byTitle = %v, err = %v", byTitle, err)
	}
	if len(items) != 2 {
		t.Fatalf("itens = %+v", items)
	}
	want := Item{ID: "spirit", Title: "The Spirit", Creator: "Will Eisner, Jules Feiffer", Year: "1974", Size: 123456}
	if items[0] != want {
		t.Fatalf("item = %+v, quer %+v", items[0], want)
	}
	if items[1].Title != "sem-titulo" {
		t.Fatalf("item sem título deveria usar o id: %+v", items[1])
	}
}

func TestSearchFallsBackToAllFields(t *testing.T) {
	fakeArchive(t)

	items, byTitle, err := Search(context.Background(), "eisner")
	if err != nil || byTitle {
		t.Fatalf("byTitle = %v, err = %v", byTitle, err)
	}
	if len(items) != 1 || items[0].ID != "contrato" {
		t.Fatalf("itens = %+v", items)
	}

	if items, _, err := Search(context.Background(), "nada"); err != nil || len(items) != 0 {
		t.Fatalf("busca sem resultado: %+v, %v", items, err)
	}
}

func TestFiles(t *testing.T) {
	fakeArchive(t)

	files, err := Files(context.Background(), "spirit")
	if err != nil {
		t.Fatal(err)
	}
	want := []File{{Name: "Spirit 2.cbz", Size: 100}, {Name: "Spirit 10.cbr", Size: 200}}
	if len(files) != 2 || files[0] != want[0] || files[1] != want[1] {
		t.Fatalf("arquivos = %+v, quer %+v", files, want)
	}

	if _, err := Files(context.Background(), "nao-existe"); err == nil {
		t.Fatal("item inexistente deveria dar erro")
	}
}

func TestDownloadURL(t *testing.T) {
	got := DownloadURL("the-spirit", "Pasta 1/The Spirit 001 (1974).cbz")
	want := BaseURL + "/download/the-spirit/Pasta%201/The%20Spirit%20001%20%281974%29.cbz"
	if got != want {
		t.Fatalf("url = %s\nquer  %s", got, want)
	}
}
