package ui

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"image"
	"io"
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
)

func TestDetectProtocol(t *testing.T) {
	cases := []struct {
		setting string
		env     map[string]string
		want    protocol
	}{
		{"auto", map[string]string{"TERM": "xterm-ghostty"}, kittyGraphics},
		{"auto", map[string]string{"TERM_PROGRAM": "ghostty"}, kittyGraphics},
		{"auto", map[string]string{"TERM": "xterm-kitty"}, kittyGraphics},
		{"auto", map[string]string{"TERM": "foot"}, sixelGraphics},
		{"auto", map[string]string{"TERM": "foot-extra"}, sixelGraphics},
		{"auto", map[string]string{"TERM": "xterm-256color"}, blocks},
		{"auto", map[string]string{"TERM": "xterm-ghostty", "TMUX": "/tmp/tmux"}, blocks},
		{"sixel", map[string]string{"TERM": "xterm-ghostty"}, sixelGraphics},
		{"blocks", map[string]string{"TERM": "foot"}, blocks},
	}
	for _, c := range cases {
		got := detectProtocol(c.setting, func(k string) string { return c.env[k] }, nil)
		if got != c.want {
			t.Errorf("detectProtocol(%q, %v) = %v, quer %v", c.setting, c.env, got, c.want)
		}
	}

	yes := func() bool { return true }
	env := func(vars map[string]string) func(string) string { return func(k string) string { return vars[k] } }
	if got := detectProtocol("auto", env(map[string]string{"TERM": "xterm-256color"}), yes); got != sixelGraphics {
		t.Errorf("terminal que anuncia Sixel: %v", got)
	}
	if got := detectProtocol("auto", env(map[string]string{"TERM": "xterm-ghostty"}), yes); got != kittyGraphics {
		t.Errorf("Ghostty não deveria depender da consulta: %v", got)
	}
	if got := detectProtocol("auto", env(map[string]string{"TMUX": "/tmp/tmux"}), yes); got != blocks {
		t.Errorf("tmux não deveria consultar o terminal: %v", got)
	}
}

func TestParseDA1(t *testing.T) {
	cases := []struct {
		resp  string
		ok    bool
		sixel bool
	}{
		{"\x1b[?62;4;22c", true, true},  // foot
		{"\x1b[?65;1;9c", true, false},  // sem Sixel
		{"lixo\x1b[?64;4c", true, true}, // tecla digitada antes da resposta
		{"\x1b[?62;4", false, false},    // ainda chegando
		{"", false, false},
	}
	for _, c := range cases {
		attrs, ok := parseDA1([]byte(c.resp))
		if ok != c.ok || hasSixel(attrs) != c.sixel {
			t.Errorf("parseDA1(%q) = %v, %v; quer ok=%v sixel=%v", c.resp, attrs, ok, c.ok, c.sixel)
		}
	}
}

func TestLayoutBox(t *testing.T) {
	cell := cellSize{w: 10, h: 20}
	area := layout{cols: 100, rows: 40, cell: cell} // 1000×800 px

	// página retrato 600×900: no ajuste de página, a altura manda
	if cols, rows := area.box(600, 900); rows != 40 || cols != 53 {
		t.Errorf("fitPage = %d×%d, quer 53×40", cols, rows)
	}

	// no ajuste de largura, a página ocupa as 100 colunas e passa da tela
	area.fit = fitWidth
	if cols, rows := area.box(600, 900); cols != 100 || rows != 75 {
		t.Errorf("fitWidth = %d×%d, quer 100×75", cols, rows)
	}

	// uma tira muito alta é reduzida para caber no limite dos placeholders
	if cols, rows := area.box(100, 10000); rows != maxCells || cols >= 100 {
		t.Errorf("tira = %d×%d, quer %d linhas e menos de 100 colunas", cols, rows, maxCells)
	}
}

var kittyCommand = regexp.MustCompile(`\x1b_G([^;\x1b]*)(?:;([^\x1b]*))?\x1b\\`)

func TestKittyTransmission(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 300, 200))
	rng := rand.New(rand.NewPCG(1, 2))
	for i := range img.Pix {
		img.Pix[i] = byte(rng.Uint32()) // ruído, para o zlib não comprimir tudo
	}

	var out bytes.Buffer
	pic, err := newKittyPicture(&out, 42, img, 30, 10)
	if err != nil {
		t.Fatal(err)
	}

	cmds := kittyCommand.FindAllStringSubmatch(out.String(), -1)
	if len(cmds) < 2 {
		t.Fatalf("esperava vários pedaços, veio %d", len(cmds))
	}
	if keys := cmds[0][1]; !strings.Contains(keys, "a=T") || !strings.Contains(keys, "U=1") ||
		!strings.Contains(keys, "i=42") || !strings.Contains(keys, "c=30") || !strings.Contains(keys, "r=10") ||
		!strings.HasSuffix(keys, "m=1") {
		t.Fatalf("chaves do primeiro pedaço: %q", keys)
	}
	if last := cmds[len(cmds)-1][1]; last != "q=2,m=0" {
		t.Fatalf("chaves do último pedaço: %q", last)
	}

	var payload strings.Builder
	for _, c := range cmds {
		if len(c[2]) > kitty.MaxChunkSize {
			t.Fatalf("pedaço com %d bytes", len(c[2]))
		}
		payload.WriteString(c[2])
	}
	compressed, err := base64.StdEncoding.DecodeString(payload.String())
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(zr)
	if len(raw) != 300*200*3 {
		t.Fatalf("RGB com %d bytes, quer %d", len(raw), 300*200*3)
	}
	if raw[3] != img.Pix[4] {
		t.Fatal("o segundo pixel deveria começar logo após os 3 bytes do primeiro")
	}

	out.Reset()
	pic.release()
	if !strings.Contains(out.String(), "a=d,d=I,i=42") {
		t.Fatalf("release não apagou a imagem: %q", out.String())
	}
}

func TestKittyPlaceholders(t *testing.T) {
	pic := &kittyPicture{id: 0x010203, cols: 4, rows: 6, rowLines: placeholderLines(0x010203, 4, 6)}

	lines := pic.lines(2, 3)
	if len(lines) != 3 {
		t.Fatalf("lines devolveu %d linhas, quer 3", len(lines))
	}
	if !strings.HasPrefix(lines[0], "\x1b[38;2;1;2;3m") {
		t.Fatalf("linha sem o id na cor: %q", lines[0])
	}
	for i, line := range lines {
		if w := ansi.StringWidth(line); w != 4 {
			t.Errorf("linha %d com largura %d, quer 4", i, w)
		}
		if row := kitty.Diacritic(2 + i); !strings.ContainsRune(line, row) {
			t.Errorf("linha %d sem o diacrítico da linha %d", i, 2+i)
		}
	}

	if got := pic.lines(5, 10); len(got) != 1 {
		t.Fatalf("rolagem no fim devolveu %d linhas, quer 1", len(got))
	}
	if pic.pixels(0, 6) != "" {
		t.Fatal("kitty não tem pixels para colar")
	}
}

func TestSixelPicture(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 40, 120))
	pic := newSixelPicture(img, 4, 6, 4)

	lines := pic.lines(1, 4)
	if len(lines) != 4 || lines[0] != "    " {
		t.Fatalf("linhas deveriam reservar 4 colunas com espaços: %q", lines)
	}

	seq := pic.pixels(1, 4)
	if !strings.HasPrefix(seq, "\x1bP") || !strings.Contains(seq, `"1;1;40;80`) {
		t.Fatalf("sixel inesperado: %.40q", seq)
	}
	if pic.pixels(1, 4) != seq {
		t.Fatal("o mesmo trecho deveria vir do cache")
	}
}

func TestPaintPixels(t *testing.T) {
	const a, b = "\x1bPq#0~\x1b\\", "\x1bPq#1~\x1b\\"
	screen := "título\n\n\n\nrodapé"
	out := paintPixels(screen, 20, []placement{
		{x: 2, y: 1, rows: 3, seq: a},
		{x: 10, y: 1, rows: 3, seq: b},
	})
	lines := strings.Split(out, "\n")

	if lines[0] != "título" || lines[1] != "" || lines[4] != "rodapé" {
		t.Fatalf("linhas fora da imagem não deveriam mudar: %q", lines)
	}
	last := lines[3]
	if w := ansi.StringWidth(last); w != 20 {
		t.Fatalf("a última linha deve preencher a largura (para o Bubble Tea não apagá-la): %d", w)
	}
	wantA := ansi.SaveCursor + ansi.CursorUp(2) + "\x1b[3G" + a + ansi.RestoreCursor
	wantB := ansi.SaveCursor + ansi.CursorUp(2) + "\x1b[11G" + b + ansi.RestoreCursor
	if !strings.HasSuffix(last, wantA+wantB) {
		t.Fatalf("última linha = %q", last)
	}
}
