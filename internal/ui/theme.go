package ui

import (
	"embed"
	"io/fs"
	"strings"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/store"
	"github.com/charmbracelet/lipgloss"
)

//go:embed themes/*.json
var themesFS embed.FS

// theme é um estilo do glamour embutido no binário.
type theme struct {
	name    string
	glamour []byte
}

// themes fica na ordem alfabética dos arquivos (dark, light, sepia).
var themes = loadThemes()

func loadThemes() []theme {
	entries, err := fs.ReadDir(themesFS, "themes")
	if err != nil {
		return nil
	}

	var out []theme
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := themesFS.ReadFile("themes/" + entry.Name())
		if err != nil {
			continue
		}
		out = append(out, theme{
			name:    strings.TrimSuffix(entry.Name(), ".json"),
			glamour: data,
		})
	}
	return out
}

// themeIndex devolve a posição do tema pelo nome; sem correspondência, usa o primeiro.
func themeIndex(name string) int {
	for i, t := range themes {
		if t.name == name {
			return i
		}
	}
	return 0
}

// palette são as cores da estante e da busca de HQs, combinando com o tema
// de leitura.
type palette struct {
	accent   lipgloss.Color // seleção, aba ativa, progresso
	onAccent lipgloss.Color // texto sobre o accent
	muted    lipgloss.Color // trilho das barras, separadores
}

var palettes = map[string]palette{
	"dark":  {accent: "#7AA2F7", onAccent: "#1A1B26", muted: "#3B4261"},
	"light": {accent: "#2E59D9", onAccent: "#FFFFFF", muted: "#C8CCDA"},
	"sepia": {accent: "#A0522D", onAccent: "#FBF0D9", muted: "#D8C8A8"},
}

func paletteFor(theme string) palette {
	if p, ok := palettes[theme]; ok {
		return p
	}
	return palettes[store.DefaultTheme]
}
