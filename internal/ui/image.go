package ui

import (
	"fmt"
	"image"
	"strings"

	"github.com/muesli/termenv"
)

const (
	maxImageWidth  = 48 // colunas
	maxImageHeight = 24 // linhas de caractere (2 pixels cada)
)

// renderImage desenha uma ilustração do livro em blocos ANSI, limitada a
// maxImageWidth×maxImageHeight.
func renderImage(img image.Image, profile termenv.Profile, maxWidth int) string {
	bounds := img.Bounds()
	srcW, srcH := bounds.Dx(), bounds.Dy()

	width := min(maxImageWidth, max(10, maxWidth))
	scale := min(
		float64(width)/float64(srcW),
		float64(maxImageHeight*2)/float64(srcH),
		1,
	)
	w := max(1, int(float64(srcW)*scale))
	h := max(2, int(float64(srcH)*scale))
	if h%2 != 0 {
		h++
	}

	var sb strings.Builder
	for _, line := range blockLines(scaleImage(img, w, h), profile) {
		sb.WriteString("  ") // mesma margem que o glamour usa no texto
		sb.WriteString(line)
		sb.WriteString("\n")
	}
	return sb.String()
}

// blockLines desenha a imagem com "▀": cada caractere mostra dois pixels, o
// de cima na cor do texto e o de baixo na cor de fundo.
func blockLines(img *image.RGBA, profile termenv.Profile) []string {
	b := img.Bounds()
	lines := make([]string, 0, (b.Dy()+1)/2)
	var sb strings.Builder
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		sb.Reset()
		for x := b.Min.X; x < b.Max.X; x++ {
			top := img.RGBAAt(x, y)
			bottom := img.RGBAAt(x, min(y+1, b.Max.Y-1))
			sb.WriteString(colorCode(top.R, top.G, top.B, false, profile))
			sb.WriteString(colorCode(bottom.R, bottom.G, bottom.B, true, profile))
			sb.WriteString("▀")
		}
		sb.WriteString("\x1b[0m")
		lines = append(lines, sb.String())
	}
	return lines
}

// blockPicture é a página desenhada em meio-blocos, para terminais sem
// protocolo gráfico.
type blockPicture struct {
	cols     int
	rowLines []string
}

func newBlockPicture(img *image.RGBA, profile termenv.Profile) *blockPicture {
	return &blockPicture{cols: img.Bounds().Dx(), rowLines: blockLines(img, profile)}
}

func (p *blockPicture) size() (int, int) { return p.cols, len(p.rowLines) }

func (p *blockPicture) lines(top, height int) []string {
	from, to := visibleRows(top, height, len(p.rowLines))
	return p.rowLines[from:to]
}

func (p *blockPicture) pixels(int, int) string { return "" }

func (p *blockPicture) release() {}

// colorCode devolve a sequência ANSI da cor no perfil do terminal.
func colorCode(r, g, b uint8, background bool, profile termenv.Profile) string {
	layer := "38" // frente
	if background {
		layer = "48" // fundo
	}

	switch profile {
	case termenv.Ascii:
		return ""
	case termenv.TrueColor:
		return fmt.Sprintf("\x1b[%s;2;%d;%d;%dm", layer, r, g, b)
	default:
		return fmt.Sprintf("\x1b[%s;5;%dm", layer, rgbTo256(r, g, b))
	}
}

// rgbTo256 aproxima a cor para o cubo 6x6x6 do xterm.
func rgbTo256(r, g, b uint8) int {
	toCube := func(v uint8) int { return (int(v)*5 + 127) / 255 }
	return 16 + 36*toCube(r) + 6*toCube(g) + toCube(b)
}
