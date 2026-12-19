// Package update instala a release mais recente do tbook no lugar do binário
// atual. As releases seguem o formato do GoReleaser: um tar.gz por plataforma
// e um checksums.txt com o sha256 de cada um.
package update

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const repo = "bernardofernandezz/tui-ebook-reader"

// APIBase é a raiz da API do GitHub; os testes a trocam por um servidor local.
var APIBase = "https://api.github.com"

// Release é a versão publicada e os arquivos que ela traz.
type Release struct {
	Tag    string  `json:"tag_name"`
	Assets []Asset `json:"assets"`
}

type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

// Latest consulta a última release publicada.
func Latest(ctx context.Context, client *http.Client) (Release, error) {
	var rel Release
	url := fmt.Sprintf("%s/repos/%s/releases/latest", APIBase, repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := client.Do(req)
	if err != nil {
		return Release{}, fmt.Errorf("consultar releases: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("consultar releases: %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return Release{}, fmt.Errorf("resposta inválida do GitHub: %w", err)
	}
	return rel, nil
}

// Newer diz se latest é uma versão maior que current. Compara só os números
// de MAJOR.MINOR.PATCH; um "v" inicial é ignorado.
func Newer(current, latest string) (bool, error) {
	a, err := parseVersion(current)
	if err != nil {
		return false, err
	}
	b, err := parseVersion(latest)
	if err != nil {
		return false, err
	}
	for i := range 3 {
		if b[i] != a[i] {
			return b[i] > a[i], nil
		}
	}
	return false, nil
}

func parseVersion(v string) ([3]int, error) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return out, fmt.Errorf("versão desconhecida: %q", v)
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return out, fmt.Errorf("versão desconhecida: %q", v)
		}
		out[i] = n
	}
	return out, nil
}

// ArchiveName é o nome do tar.gz da plataforma: sem o "v" da tag, como o
// GoReleaser grava.
func ArchiveName(tag, goos, goarch string) string {
	return fmt.Sprintf("tbook_%s_%s_%s.tar.gz", strings.TrimPrefix(tag, "v"), goos, goarch)
}

// Apply baixa a release para a plataforma, confere o checksum e troca o
// binário em exe. A troca é atômica: o arquivo novo é gravado ao lado e
// movido por cima, então um erro no meio não deixa o tbook quebrado.
func Apply(ctx context.Context, client *http.Client, rel Release, goos, goarch, exe string) error {
	archive := ArchiveName(rel.Tag, goos, goarch)
	archiveURL, ok := assetURL(rel, archive)
	if !ok {
		return fmt.Errorf("a release %s não tem build para %s/%s", rel.Tag, goos, goarch)
	}
	sumsURL, ok := assetURL(rel, "checksums.txt")
	if !ok {
		return fmt.Errorf("a release %s não tem checksums.txt", rel.Tag)
	}

	data, err := download(ctx, client, archiveURL)
	if err != nil {
		return err
	}
	sums, err := download(ctx, client, sumsURL)
	if err != nil {
		return err
	}
	want, err := checksumFor(sums, archive)
	if err != nil {
		return err
	}
	if got := sha256Hex(data); got != want {
		return fmt.Errorf("checksum de %s não confere: esperado %s, veio %s", archive, want, got)
	}

	bin, err := extractBinary(data, "tbook")
	if err != nil {
		return err
	}
	return replaceFile(exe, bin)
}

func assetURL(rel Release, name string) (string, bool) {
	for _, a := range rel.Assets {
		if a.Name == name {
			return a.URL, true
		}
	}
	return "", false
}

func download(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("baixar %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("baixar %s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// checksumFor acha o sha256 de name no formato "hash  nome" do checksums.txt.
func checksumFor(sums []byte, name string) (string, error) {
	sc := bufio.NewScanner(strings.NewReader(string(sums)))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 2 && fields[1] == name {
			return fields[0], nil
		}
	}
	return "", fmt.Errorf("checksums.txt não lista %s", name)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// extractBinary devolve o arquivo file de dentro do tar.gz.
func extractBinary(archive []byte, file string) ([]byte, error) {
	zr, err := gzip.NewReader(strings.NewReader(string(archive)))
	if err != nil {
		return nil, fmt.Errorf("pacote inválido: %w", err)
	}
	tr := tar.NewReader(zr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("pacote não tem o arquivo %s", file)
		}
		if err != nil {
			return nil, fmt.Errorf("pacote inválido: %w", err)
		}
		if filepath.Base(hdr.Name) == file && hdr.Typeflag == tar.TypeReg {
			return io.ReadAll(tr)
		}
	}
}

func replaceFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tbook-update-*")
	if err != nil {
		return fmt.Errorf("sem permissão para gravar em %s: %w", dir, err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o755); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
