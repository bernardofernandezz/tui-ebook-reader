package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		current, latest string
		want            bool
	}{
		{"v0.1.0", "v0.2.0", true},
		{"0.9.9", "v1.0.0", true},
		{"v1.2.3", "v1.2.3", false},
		{"v1.10.0", "v1.9.0", false},
	}
	for _, c := range cases {
		got, err := Newer(c.current, c.latest)
		if err != nil || got != c.want {
			t.Errorf("Newer(%s, %s) = %v, %v; quer %v", c.current, c.latest, got, err, c.want)
		}
	}
	if _, err := Newer("dev", "v1.0.0"); err == nil {
		t.Error("versão de desenvolvimento deveria dar erro")
	}
}

func TestArchiveName(t *testing.T) {
	if got := ArchiveName("v1.2.3", "linux", "amd64"); got != "tbook_1.2.3_linux_amd64.tar.gz" {
		t.Errorf("ArchiveName = %s", got)
	}
}

// fakeRelease monta um servidor que responde como a API e os downloads do
// GitHub. checksum sobrescreve o sha256 publicado, para simular um arquivo
// adulterado.
func fakeRelease(t *testing.T, binary []byte, checksum string) *httptest.Server {
	t.Helper()
	archive := tarball(t, binary)
	name := ArchiveName("v9.0.0", "linux", "amd64")
	if checksum == "" {
		checksum = sha256Hex(archive)
	}
	sums := fmt.Sprintf("%s  %s\n", checksum, name)

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/" + repo + "/releases/latest":
			fmt.Fprintf(w, `{"tag_name":"v9.0.0","assets":[
				{"name":%q,"browser_download_url":%q},
				{"name":"checksums.txt","browser_download_url":%q}]}`,
				name, srv.URL+"/dl/"+name, srv.URL+"/dl/checksums.txt")
		case "/dl/" + name:
			w.Write(archive)
		case "/dl/checksums.txt":
			fmt.Fprint(w, sums)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	old := APIBase
	APIBase = srv.URL
	t.Cleanup(func() { APIBase = old })
	return srv
}

func tarball(t *testing.T, binary []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	tw.WriteHeader(&tar.Header{Name: "LICENSE", Mode: 0o644, Size: 2, Typeflag: tar.TypeReg})
	tw.Write([]byte("hi"))
	tw.WriteHeader(&tar.Header{Name: "tbook", Mode: 0o755, Size: int64(len(binary)), Typeflag: tar.TypeReg})
	tw.Write(binary)
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func TestApplyReplacesBinary(t *testing.T) {
	srv := fakeRelease(t, []byte("novo binário"), "")
	exe := filepath.Join(t.TempDir(), "tbook")
	os.WriteFile(exe, []byte("velho"), 0o755)

	rel, err := Latest(context.Background(), srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	if rel.Tag != "v9.0.0" {
		t.Fatalf("tag = %s", rel.Tag)
	}
	if err := Apply(context.Background(), srv.Client(), rel, "linux", "amd64", exe); err != nil {
		t.Fatal(err)
	}

	got, _ := os.ReadFile(exe)
	if string(got) != "novo binário" {
		t.Fatalf("binário = %q", got)
	}
	if info, _ := os.Stat(exe); info.Mode().Perm() != 0o755 {
		t.Fatalf("permissão = %v", info.Mode().Perm())
	}
	entries, _ := os.ReadDir(filepath.Dir(exe))
	if len(entries) != 1 {
		t.Fatalf("sobrou arquivo temporário: %v", entries)
	}
}

func TestApplyRefusesBadChecksum(t *testing.T) {
	srv := fakeRelease(t, []byte("binário"), strings.Repeat("0", 64))
	exe := filepath.Join(t.TempDir(), "tbook")
	os.WriteFile(exe, []byte("velho"), 0o755)

	rel, _ := Latest(context.Background(), srv.Client())
	err := Apply(context.Background(), srv.Client(), rel, "linux", "amd64", exe)
	if err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("err = %v; quer erro de checksum", err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "velho" {
		t.Fatalf("binário foi trocado mesmo com checksum errado: %q", got)
	}
}

func TestApplyMissingPlatform(t *testing.T) {
	srv := fakeRelease(t, []byte("x"), "")
	rel, _ := Latest(context.Background(), srv.Client())
	err := Apply(context.Background(), srv.Client(), rel, "windows", "amd64", "tbook.exe")
	if err == nil || !strings.Contains(err.Error(), "windows/amd64") {
		t.Fatalf("err = %v", err)
	}
}
