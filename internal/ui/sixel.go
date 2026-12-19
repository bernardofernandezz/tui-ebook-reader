package ui

import (
	"bytes"
	"image"
	"strings"

	"github.com/mattn/go-sixel"
)

// sixelPicture pinta com Sixel. As linhas de texto são só espaços que
// reservam o lugar; os pixels são colados por cima com paintPixels.
type sixelPicture struct {
	img        *image.RGBA
	cols, rows int

	// o View roda a cada tecla; a codificação só é refeita quando o trecho
	// visível muda
	cachedFrom, cachedTo int
	cached               string
}

// newSixelPicture já codifica as primeiras visible linhas: o paint roda em
// segundo plano, e assim a primeira exibição não trava a interface.
func newSixelPicture(img *image.RGBA, cols, rows, visible int) *sixelPicture {
	p := &sixelPicture{img: img, cols: cols, rows: rows}
	p.pixels(0, visible)
	return p
}

func (p *sixelPicture) size() (int, int) { return p.cols, p.rows }

func (p *sixelPicture) lines(top, height int) []string {
	from, to := visibleRows(top, height, p.rows)
	blank := strings.Repeat(" ", p.cols)
	out := make([]string, to-from)
	for i := range out {
		out[i] = blank
	}
	return out
}

func (p *sixelPicture) pixels(top, height int) string {
	from, to := visibleRows(top, height, p.rows)
	if from == to {
		return ""
	}
	if p.cached != "" && p.cachedFrom == from && p.cachedTo == to {
		return p.cached
	}

	cellH := p.img.Bounds().Dy() / p.rows
	crop := p.img.SubImage(image.Rect(0, from*cellH, p.img.Bounds().Dx(), to*cellH))

	// escrevendo num bytes.Buffer, o encoder não tem como falhar
	var buf bytes.Buffer
	_ = sixel.NewEncoder(&buf).Encode(crop)
	p.cachedFrom, p.cachedTo, p.cached = from, to, buf.String()
	return p.cached
}

func (p *sixelPicture) release() {}
