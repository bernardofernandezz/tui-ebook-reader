package ui

import (
	"image"
	"io"
	"os"
	"slices"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"golang.org/x/image/draw"
)

// protocol é a forma de desenhar imagens que o terminal entende.
type protocol int

const (
	blocks        protocol = iota // meio-bloco colorido: funciona em qualquer terminal
	kittyGraphics                 // Ghostty, kitty
	sixelGraphics                 // foot, WezTerm, mlterm, xterm -ti vt340
)

// detectProtocol usa a preferência do config ("kitty", "sixel", "blocks") ou,
// em "auto", as variáveis que os terminais exportam. Quando elas não bastam
// (o foot pode rodar com TERM=xterm-256color), probe pergunta ao terminal se
// ele entende Sixel.
func detectProtocol(setting string, getenv func(string) string, probe func() bool) protocol {
	switch setting {
	case "kitty":
		return kittyGraphics
	case "sixel":
		return sixelGraphics
	case "blocks":
		return blocks
	}

	// dentro do tmux as sequências gráficas não chegam ao terminal
	if getenv("TMUX") != "" {
		return blocks
	}

	term := getenv("TERM")
	program := getenv("TERM_PROGRAM")
	switch {
	case term == "xterm-ghostty", term == "xterm-kitty", program == "ghostty",
		getenv("GHOSTTY_RESOURCES_DIR") != "", getenv("KITTY_WINDOW_ID") != "":
		return kittyGraphics
	case strings.HasPrefix(term, "foot"), strings.HasPrefix(term, "mlterm"),
		program == "WezTerm", getenv("WEZTERM_EXECUTABLE") != "", program == "iTerm.app":
		return sixelGraphics
	case probe != nil && probe():
		return sixelGraphics
	}
	return blocks
}

// probeSixel consulta o terminal uma vez só por execução: a estante e o
// leitor se alternam várias vezes no mesmo terminal.
var probeSixel = sync.OnceValue(querySixel)

// queryDA1 pede os atributos primários do dispositivo; a resposta tem a forma
// ESC [ ? 62 ; 4 ; ... c, e o atributo 4 é Sixel.
const queryDA1 = "\x1b[c"

// parseDA1 extrai os atributos da resposta ao DA1; ok é falso enquanto ela
// não chegou inteira.
func parseDA1(resp []byte) (attrs []string, ok bool) {
	s := string(resp)
	start := strings.Index(s, "\x1b[?")
	if start < 0 {
		return nil, false
	}
	s = s[start+3:]
	end := strings.IndexByte(s, 'c')
	if end < 0 {
		return nil, false
	}
	return strings.Split(s[:end], ";"), true
}

func hasSixel(attrs []string) bool { return slices.Contains(attrs, "4") }

// cellSize é o tamanho de uma célula do terminal em pixels.
type cellSize struct{ w, h int }

// fallbackCell vale quando o terminal não informa pixels: a proporção 1:2 é
// a mais comum.
var fallbackCell = cellSize{w: 10, h: 20}

// maxCells limita linhas e colunas de uma imagem: é o maior índice que os
// placeholders do kitty conseguem codificar.
const maxCells = 297

type fitMode int

const (
	fitPage  fitMode = iota // a página inteira cabe na tela
	fitWidth                // a página ocupa a largura e rola na vertical
)

// layout descreve onde a página vai ser desenhada.
type layout struct {
	fit  fitMode
	cols int // área disponível, em células
	rows int
	cell cellSize
}

// box calcula quantas células a imagem ocupa, mantendo a proporção.
func (l layout) box(imgW, imgH int) (cols, rows int) {
	areaW := float64(l.cols * l.cell.w)
	areaH := float64(l.rows * l.cell.h)
	scale := areaW / float64(imgW)
	if l.fit == fitPage {
		scale = min(scale, areaH/float64(imgH))
	}

	pxW := float64(imgW) * scale
	pxH := float64(imgH) * scale
	if rows := pxH / float64(l.cell.h); rows > maxCells {
		pxW, pxH = pxW*maxCells/rows, pxH*maxCells/rows
	}

	cols = max(1, min(l.cols, int(pxW/float64(l.cell.w)+0.5)))
	rows = max(1, min(maxCells, int(pxH/float64(l.cell.h)+0.5)))
	return cols, rows
}

// picture é uma imagem pronta para a tela, ocupando cols×rows células.
type picture interface {
	size() (cols, rows int)
	// lines devolve as linhas [top, top+height), cada uma com cols colunas.
	lines(top, height int) []string
	// pixels é o que precisa ser pintado por cima dessas linhas depois que
	// elas forem escritas (Sixel); vazio nos outros protocolos.
	pixels(top, height int) string
	// release libera o que a imagem ocupa no terminal.
	release()
}

// placement é uma imagem Sixel a pintar na tela: canto superior esquerdo em
// (x, y) e rows linhas de altura.
type placement struct {
	x, y, rows int
	seq        string
}

// paintPixels cola as imagens Sixel na tela montada. Cada imagem vai no fim
// da última linha que ocupa: a linha é completada até a borda (assim o Bubble
// Tea não apaga o resto dela), o cursor sobe até o topo da imagem, pinta e
// volta para onde estava.
func paintPixels(screen string, width int, placements []placement) string {
	if len(placements) == 0 {
		return screen
	}
	lines := strings.Split(screen, "\n")
	for _, p := range placements {
		i := p.y + p.rows - 1
		if p.seq == "" || p.y < 0 || i >= len(lines) {
			continue
		}
		line := lines[i]
		if w := ansi.StringWidth(line); w < width {
			line += strings.Repeat(" ", width-w)
		}
		lines[i] = line + ansi.SaveCursor + cursorUp(p.rows-1) +
			ansi.CursorHorizontalAbsolute(p.x+1) + p.seq + ansi.RestoreCursor
	}
	return strings.Join(lines, "\n")
}

func cursorUp(n int) string {
	if n <= 0 {
		return ""
	}
	return ansi.CursorUp(n)
}

// screenClear coordena a limpeza de tela de que o Sixel precisa: os pixels
// ficam no terminal até alguém apagá-los, e o Bubble Tea só reescreve as
// linhas cujo texto mudou. Quando o que está desenhado muda de lugar, a tela
// é limpa, e as imagens só voltam a ser pintadas depois da limpeza (para não
// serem pintadas e apagadas logo em seguida).
type screenClear struct {
	shown   any
	pending int
}

type screenClearedMsg struct{}

func (c *screenClear) update(proto protocol, frame any) tea.Cmd {
	if frame == c.shown {
		return nil
	}
	c.shown = frame
	if proto != sixelGraphics {
		return nil
	}
	c.pending++
	return tea.Sequence(tea.ClearScreen, func() tea.Msg { return screenClearedMsg{} })
}

func (c *screenClear) cleared() { c.pending-- }

func (c *screenClear) busy() bool { return c.pending > 0 }

// painter transforma imagens em pictures no protocolo do terminal.
type painter struct {
	proto   protocol
	profile termenv.Profile
	out     io.Writer // destino das transmissões do kitty
	ids     *kittyIDs
}

func newPainter(proto protocol) *painter {
	return &painter{
		proto:   proto,
		profile: lipgloss.ColorProfile(),
		out:     &syncWriter{w: os.Stdout},
		ids:     newKittyIDs(),
	}
}

// paint é chamado fora da goroutine do Bubble Tea: não toca no model.
func (p *painter) paint(img image.Image, l layout) (picture, error) {
	b := img.Bounds()
	cols, rows := l.box(b.Dx(), b.Dy())

	switch p.proto {
	case kittyGraphics:
		// o terminal escala; só reduzimos para não transmitir pixels à toa
		w := min(b.Dx(), cols*l.cell.w)
		h := min(b.Dy(), rows*l.cell.h)
		return newKittyPicture(p.out, p.ids.next(), scaleImage(img, w, h), cols, rows)
	case sixelGraphics:
		return newSixelPicture(scaleImage(img, cols*l.cell.w, rows*l.cell.h), cols, rows, l.rows), nil
	default:
		return newBlockPicture(scaleImage(img, cols, rows*2), p.profile), nil
	}
}

// close apaga do terminal o que foi transmitido.
func (p *painter) close() {
	if p.proto == kittyGraphics {
		p.ids.deleteAll(p.out)
	}
}

func scaleImage(img image.Image, w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Src, nil)
	return dst
}

// visibleRows limita [top, top+height) às linhas que existem.
func visibleRows(top, height, rows int) (from, to int) {
	from = min(max(0, top), rows)
	return from, min(rows, from+height)
}
