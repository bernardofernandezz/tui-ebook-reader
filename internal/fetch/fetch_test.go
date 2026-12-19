package fetch

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestToFile(t *testing.T) {
	body := strings.Repeat("hq", 5000)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ok" {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, body)
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "hq.cbz")
	var lastDone int64
	err := ToFile(context.Background(), srv.Client(), srv.URL+"/ok", dest, func(done, total int64) {
		lastDone = done
	})
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(dest); string(data) != body {
		t.Fatal("conteúdo baixado diferente do servidor")
	}
	if lastDone != int64(len(body)) {
		t.Fatalf("último progresso = %d, quer %d", lastDone, len(body))
	}

	missing := filepath.Join(t.TempDir(), "nada.cbz")
	if err := ToFile(context.Background(), srv.Client(), srv.URL+"/404", missing, nil); err == nil {
		t.Fatal("404 deveria dar erro")
	}
	if _, err := os.Stat(missing + ".part"); !os.IsNotExist(err) {
		t.Fatal("arquivo temporário deveria ter sido removido")
	}
}

func TestSafeName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Pride and Prejudice", "Pride and Prejudice"},
		{"The Spirit Magazine 001 (1974) (Warren).cbz", "The Spirit Magazine 001 (1974) (Warren).cbz"},
		{"Gibi: Turma da Mônica, nº 36", "Gibi - Turma da Mônica, nº 36"},
		{"A/B:C*D?", "A-B - C-D"},
		{"  ...  ", ""},
	}
	for _, c := range cases {
		if got := SafeName(c.in); got != c.want {
			t.Errorf("SafeName(%q) = %q, quer %q", c.in, got, c.want)
		}
	}
}
