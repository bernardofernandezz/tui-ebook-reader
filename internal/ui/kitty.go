package ui

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"fmt"
	"image"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
)

// kittyPicture usa os placeholders Unicode do protocolo do kitty: a imagem é
// transmitida uma vez, fora do View, e cada célula vira um caractere comum
// (U+10EEEE + diacríticos de linha e coluna) com o id da imagem na cor do
// texto. Para o Bubble Tea isso é só texto: rolar, redimensionar e trocar de
// tela funcionam sem nenhum cuidado especial.
type kittyPicture struct {
	out        io.Writer
	id         int
	cols, rows int
	rowLines   []string
}

func newKittyPicture(out io.Writer, id int, img *image.RGBA, cols, rows int) (*kittyPicture, error) {
	payload, err := kittyPayload(img)
	if err != nil {
		return nil, err
	}
	header := fmt.Sprintf("a=T,U=1,f=24,o=z,q=2,i=%d,s=%d,v=%d,c=%d,r=%d",
		id, img.Bounds().Dx(), img.Bounds().Dy(), cols, rows)
	if _, err := out.Write(kittyChunks(header, payload)); err != nil {
		return nil, err
	}

	return &kittyPicture{out: out, id: id, cols: cols, rows: rows, rowLines: placeholderLines(id, cols, rows)}, nil
}

// kittyPayload é o RGB da imagem comprimido com zlib e em base64.
func kittyPayload(img *image.RGBA) ([]byte, error) {
	var compressed bytes.Buffer
	zw, err := zlib.NewWriterLevel(&compressed, zlib.BestSpeed)
	if err != nil {
		return nil, err
	}

	b := img.Bounds()
	row := make([]byte, 0, b.Dx()*3)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row = row[:0]
		pix := img.Pix[img.PixOffset(b.Min.X, y):img.PixOffset(b.Max.X, y)]
		for i := 0; i < len(pix); i += 4 {
			row = append(row, pix[i], pix[i+1], pix[i+2])
		}
		if _, err := zw.Write(row); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}

	out := make([]byte, base64.StdEncoding.EncodedLen(compressed.Len()))
	base64.StdEncoding.Encode(out, compressed.Bytes())
	return out, nil
}

// kittyChunks divide o payload nos pedaços de até 4096 bytes que o protocolo
// exige. Só o primeiro leva as chaves; m=1 avisa que vem mais.
func kittyChunks(header string, payload []byte) []byte {
	var buf bytes.Buffer
	for first := true; first || len(payload) > 0; first = false {
		n := min(len(payload), kitty.MaxChunkSize)
		chunk := payload[:n]
		payload = payload[n:]

		var opts []string
		if first {
			opts = append(opts, header)
		} else {
			opts = append(opts, "q=2")
		}
		if len(payload) > 0 {
			opts = append(opts, "m=1")
		} else if !first {
			opts = append(opts, "m=0")
		}
		buf.WriteString(ansi.KittyGraphics(chunk, opts...))
	}
	return buf.Bytes()
}

// placeholderLines monta as linhas da imagem: o id vai na cor RGB do texto.
func placeholderLines(id, cols, rows int) []string {
	color := fmt.Sprintf("\x1b[38;2;%d;%d;%dm", id>>16&0xff, id>>8&0xff, id&0xff)
	lines := make([]string, rows)
	var sb strings.Builder
	for r := range rows {
		sb.Reset()
		sb.WriteString(color)
		for c := range cols {
			sb.WriteRune(kitty.Placeholder)
			sb.WriteRune(kitty.Diacritic(r))
			sb.WriteRune(kitty.Diacritic(c))
		}
		sb.WriteString("\x1b[39m")
		lines[r] = sb.String()
	}
	return lines
}

func (p *kittyPicture) size() (int, int) { return p.cols, p.rows }

func (p *kittyPicture) lines(top, height int) []string {
	from, to := visibleRows(top, height, p.rows)
	return p.rowLines[from:to]
}

func (p *kittyPicture) pixels(int, int) string { return "" }

func (p *kittyPicture) release() {
	p.out.Write([]byte(ansi.KittyGraphics(nil, "a=d", "d=I", fmt.Sprintf("i=%d", p.id), "q=2")))
}

// kittyIDs gera ids de imagem. Os ids valem para o terminal inteiro, então a
// base vem do pid para não colidir com outra instância aberta; o limite de
// 24 bits é o que cabe na cor RGB dos placeholders.
type kittyIDs struct {
	base uint32
	n    atomic.Uint32
}

func newKittyIDs() *kittyIDs {
	k := &kittyIDs{base: uint32(os.Getpid()%1000) * 10000}
	k.n.Store(k.base)
	return k
}

func (k *kittyIDs) next() int { return int(k.n.Add(1)) }

// deleteAll apaga do terminal todas as imagens com ids já gerados, inclusive
// as que ainda estavam sendo transmitidas.
func (k *kittyIDs) deleteAll(out io.Writer) {
	first, last := k.base+1, k.n.Load()
	if last < first {
		return
	}
	out.Write([]byte(ansi.KittyGraphics(nil, "a=d", "d=R",
		fmt.Sprintf("x=%d", first), fmt.Sprintf("y=%d", last), "q=2")))
}

// syncWriter serializa as transmissões feitas por goroutines diferentes. Cada
// transmissão é uma única chamada a Write, o que também evita que ela se
// misture com o que o Bubble Tea escreve.
type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}
