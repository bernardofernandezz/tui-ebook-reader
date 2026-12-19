// Package fetch baixa arquivos para a biblioteca sem deixar lixo para trás.
package fetch

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"
)

// Progress recebe os bytes baixados e o total (0 se o servidor não informar).
type Progress func(done, total int64)

// ToFile grava num arquivo temporário e só renomeia no fim: se a conexão cair
// ou o download for cancelado, não fica arquivo pela metade na biblioteca.
func ToFile(ctx context.Context, client *http.Client, url, dest string, progress Progress) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download: %s devolveu %s", url, resp.Status)
	}

	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}

	var body io.Reader = resp.Body
	if progress != nil {
		body = &progressReader{r: resp.Body, total: resp.ContentLength, report: progress}
	}
	_, err = io.Copy(f, body)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}

// progressReader avisa o progresso no máximo a cada reportEvery, e sempre no
// fim, para não inundar a interface com mensagens.
type progressReader struct {
	r      io.Reader
	done   int64
	total  int64
	last   time.Time
	report Progress
}

const reportEvery = 100 * time.Millisecond

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.done += int64(n)
	if err == io.EOF || time.Since(p.last) >= reportEvery {
		p.last = time.Now()
		p.report(p.done, p.total)
	}
	return n, err
}

// SafeName deixa apenas o que é seguro em nome de arquivo. Os dois-pontos,
// comuns em títulos ("Batman: Ano Um"), viram um travessão.
func SafeName(title string) string {
	title = strings.ReplaceAll(title, ":", " - ")
	safe := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
			return r
		case strings.ContainsRune(" -_.,()[]#&'", r):
			return r
		default:
			return '-'
		}
	}, title)
	safe = strings.Join(strings.Fields(safe), " ")
	return strings.Trim(safe, " -.")
}
