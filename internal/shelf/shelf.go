// Package shelf lê o que a biblioteca mostra de cada arquivo (título, autor,
// páginas e capa) e guarda isso em cache, para a estante abrir na hora mesmo
// com HQs de centenas de MB.
package shelf

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/comic"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/epub"
	"golang.org/x/image/draw"
)

// thumbWidth basta para a capa na estante sem guardar imagens enormes.
const thumbWidth = 240

// cacheVersion muda quando o formato do cache muda, invalidando o antigo.
const cacheVersion = 1

type Item struct {
	Path   string
	Comic  bool
	Title  string
	Author string
	Pages  int         // só nas HQs
	Cover  image.Image // miniatura; nil se o arquivo não tiver capa
}

// FallbackTitle é o título tirado do nome do arquivo, usado enquanto os
// metadados não chegam.
func FallbackTitle(path string) string {
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}

// Load devolve o item do cache se o arquivo não mudou; senão abre o arquivo e
// atualiza o cache.
func Load(path string) (Item, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Item{}, err
	}

	base := cachePath(path)
	if item, ok := readCache(base, path, info); ok {
		return item, nil
	}

	item, err := open(path)
	if err != nil {
		return Item{}, err
	}
	writeCache(base, item, info)
	return item, nil
}

func open(path string) (Item, error) {
	if comic.IsComic(path) {
		c, err := comic.Open(path)
		if err != nil {
			return Item{}, err
		}
		defer c.Close()
		return Item{Path: path, Comic: true, Title: c.Title, Author: c.Writer, Pages: c.Len(), Cover: thumbnail(c.Cover())}, nil
	}

	book, err := epub.Open(path)
	if err != nil {
		return Item{}, err
	}
	title := book.Title
	if title == "" {
		title = FallbackTitle(path)
	}
	return Item{Path: path, Title: title, Author: book.Author, Cover: thumbnail(book.Cover())}, nil
}

func thumbnail(img image.Image) image.Image {
	if img == nil {
		return nil
	}
	b := img.Bounds()
	if b.Dx() <= thumbWidth {
		return img
	}
	dst := image.NewRGBA(image.Rect(0, 0, thumbWidth, max(1, b.Dy()*thumbWidth/b.Dx())))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return dst
}

// cached é o que vai para o JSON do cache, junto com o que identifica a
// versão do arquivo.
type cached struct {
	Version  int       `json:"version"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
	Comic    bool      `json:"comic"`
	Title    string    `json:"title"`
	Author   string    `json:"author"`
	Pages    int       `json:"pages"`
	HasCover bool      `json:"has_cover"`
}

// cachePath é o caminho, sem extensão, dos arquivos de cache do item.
func cachePath(path string) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	sum := sha256.Sum256([]byte(abs))
	return filepath.Join(dir, "tbook", "shelf", hex.EncodeToString(sum[:12]))
}

func readCache(base, path string, info os.FileInfo) (Item, bool) {
	if base == "" {
		return Item{}, false
	}
	data, err := os.ReadFile(base + ".json")
	if err != nil {
		return Item{}, false
	}
	var c cached
	if json.Unmarshal(data, &c) != nil || c.Version != cacheVersion ||
		c.Size != info.Size() || !c.Modified.Equal(info.ModTime()) {
		return Item{}, false
	}

	item := Item{Path: path, Comic: c.Comic, Title: c.Title, Author: c.Author, Pages: c.Pages}
	if c.HasCover {
		f, err := os.Open(base + ".png")
		if err != nil {
			return Item{}, false
		}
		defer f.Close()
		if item.Cover, err = png.Decode(f); err != nil {
			return Item{}, false
		}
	}
	return item, true
}

// writeCache é o melhor esforço: sem cache, a estante só fica mais lenta.
func writeCache(base string, item Item, info os.FileInfo) {
	if base == "" || os.MkdirAll(filepath.Dir(base), 0o755) != nil {
		return
	}
	if item.Cover != nil {
		f, err := os.Create(base + ".png")
		if err != nil {
			return
		}
		err = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(f, item.Cover)
		if f.Close() != nil || err != nil {
			return
		}
	}

	data, err := json.Marshal(cached{
		Version: cacheVersion, Size: info.Size(), Modified: info.ModTime(),
		Comic: item.Comic, Title: item.Title, Author: item.Author, Pages: item.Pages,
		HasCover: item.Cover != nil,
	})
	if err == nil {
		os.WriteFile(base+".json", data, 0o644)
	}
}
