// Package comic abre HQs em CBZ (zip) e CBR (rar): uma lista ordenada de
// páginas, cada uma uma imagem.
package comic

import (
	"bufio"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/natsort"
	_ "golang.org/x/image/webp"
)

// Extensions são as extensões de arquivo tratadas como HQ.
var Extensions = []string{".cbz", ".cbr"}

var imageExts = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}

// IsComic informa, pela extensão, se o arquivo é uma HQ.
func IsComic(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	for _, e := range Extensions {
		if ext == e {
			return true
		}
	}
	return false
}

type Comic struct {
	Title  string
	Writer string
	Path   string
	Pages  []string
	src    source
}

// source dá acesso às entradas do arquivo pelo nome.
type source interface {
	names() []string
	open(name string) (io.ReadCloser, error)
	Close() error
}

// Open detecta o formato pelo conteúdo, não pela extensão: muitos .cbr na
// internet são zip, e vice-versa.
func Open(file string) (*Comic, error) {
	abs, err := filepath.Abs(file)
	if err != nil {
		return nil, err
	}

	src, err := openSource(abs)
	if err != nil {
		return nil, fmt.Errorf("abrir hq: %w", err)
	}

	c := &Comic{
		Title: strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs)),
		Path:  abs,
		Pages: pageNames(src.names()),
		src:   src,
	}
	if len(c.Pages) == 0 {
		src.Close()
		return nil, fmt.Errorf("abrir hq: nenhuma página encontrada em %s", filepath.Base(abs))
	}
	c.readComicInfo()
	return c, nil
}

func openSource(file string) (source, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	magic, err := bufio.NewReader(f).Peek(7)
	f.Close()
	if err != nil {
		return nil, errors.New("arquivo vazio ou corrompido")
	}

	switch {
	case bytes.HasPrefix(magic, []byte("PK\x03\x04")):
		return openZip(file)
	case bytes.HasPrefix(magic, []byte("Rar!\x1a\x07")):
		return openRar(file)
	default:
		return nil, errors.New("formato não reconhecido (esperava zip ou rar)")
	}
}

// pageNames filtra as imagens e as coloca em ordem de leitura.
func pageNames(names []string) []string {
	var pages []string
	for _, name := range names {
		base := path.Base(name)
		if strings.HasPrefix(base, ".") || strings.Contains(name, "__MACOSX/") {
			continue
		}
		if imageExts[strings.ToLower(path.Ext(name))] {
			pages = append(pages, name)
		}
	}
	sort.Slice(pages, func(i, j int) bool { return natsort.Less(pages[i], pages[j]) })
	return pages
}

func (c *Comic) Key() string { return c.Path }

func (c *Comic) Len() int { return len(c.Pages) }

// Page decodifica a página i. Pode ser chamada de várias goroutines.
func (c *Comic) Page(i int) (image.Image, error) {
	if i < 0 || i >= len(c.Pages) {
		return nil, fmt.Errorf("página %d não existe", i+1)
	}
	r, err := c.src.open(c.Pages[i])
	if err != nil {
		return nil, err
	}
	defer r.Close()

	img, _, err := image.Decode(bufio.NewReader(r))
	if err != nil {
		return nil, fmt.Errorf("página %d: %w", i+1, err)
	}
	return img, nil
}

// Cover é a primeira página, ou nil se ela não puder ser lida.
func (c *Comic) Cover() image.Image {
	img, _ := c.Page(0)
	return img
}

func (c *Comic) Close() error { return c.src.Close() }

// comicInfo é o subconjunto do ComicInfo.xml (padrão do ComicRack) que usamos.
type comicInfo struct {
	Title  string `xml:"Title"`
	Series string `xml:"Series"`
	Number string `xml:"Number"`
	Writer string `xml:"Writer"`
}

func (c *Comic) readComicInfo() {
	for _, name := range c.src.names() {
		if !strings.EqualFold(path.Base(name), "ComicInfo.xml") {
			continue
		}
		r, err := c.src.open(name)
		if err != nil {
			return
		}
		defer r.Close()

		var info comicInfo
		if xml.NewDecoder(r).Decode(&info) != nil {
			return
		}
		if title := info.title(); title != "" {
			c.Title = title
		}
		c.Writer = info.Writer
		return
	}
}

func (i comicInfo) title() string {
	series := strings.TrimSpace(i.Series)
	if series == "" {
		return strings.TrimSpace(i.Title)
	}
	if i.Number != "" {
		series += " #" + strings.TrimSpace(i.Number)
	}
	return series
}
