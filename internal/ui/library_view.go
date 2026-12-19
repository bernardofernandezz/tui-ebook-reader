package ui

import (
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/lucasb-eyer/go-colorful"
)

func (m *libraryModel) View() string {
	if m.width == 0 {
		return ""
	}

	lines := []string{m.header(), ""}
	grid, placements := m.grid(m.height - shelfChrome)
	lines = append(lines, grid...)
	lines = append(lines, "")
	lines = append(lines, m.details()...)
	lines = append(lines, m.footer())

	for i, line := range lines {
		lines[i] = ansi.Truncate(line, m.width, "")
	}
	return paintPixels(strings.Join(lines, "\n"), m.width, placements)
}

func (m *libraryModel) header() string {
	accent := lipgloss.NewStyle().Foreground(m.pal.accent).Bold(true)
	active := lipgloss.NewStyle().Background(m.pal.accent).Foreground(m.pal.onAccent).Bold(true)

	counts := [3]int{len(m.cards)}
	for _, c := range m.cards {
		if c.comic {
			counts[tabComics]++
		} else {
			counts[tabBooks]++
		}
	}

	parts := []string{" " + accent.Render("tbook") + "  "}
	for i, name := range tabNames {
		label := fmt.Sprintf(" %s %d ", name, counts[i])
		if shelfTab(i) == m.tab {
			parts = append(parts, active.Render(label))
		} else {
			parts = append(parts, chromeStyle.Render(label))
		}
	}
	left := strings.Join(parts, " ")

	right := chromeStyle.Render("ordem: ") + sortModes[m.sort] + " "
	if m.query != "" && !m.filtering {
		right = accent.Render("“"+m.query+"”") + chromeStyle.Render(" · ") + right
	}
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 2 {
		return left
	}
	return left + strings.Repeat(" ", gap) + right
}

// grid monta as linhas visíveis da grade com height linhas; as coordenadas
// dos pixels contam o cabeçalho e o espaço abaixo dele.
func (m *libraryModel) grid(height int) ([]string, []placement) {
	lines := make([]string, height)
	if len(m.view) == 0 {
		return m.empty(height), nil
	}
	if m.clear.busy() {
		return lines, nil
	}

	coverCols, coverRows := m.coverSize()
	perRow, rowHeight := m.perRow(), m.rowHeight()
	gridWidth := perRow*coverCols + (perRow-1)*cardGap
	left := max(0, (m.width-gridWidth)/2)
	margin := strings.Repeat(" ", left)
	gap := strings.Repeat(" ", cardGap)

	var placements []placement
	cards := m.visibleCards()
	for r := 0; r*perRow < len(cards); r++ {
		row := cards[r*perRow : min(len(cards), (r+1)*perRow)]
		top := r * rowHeight
		cells := make([][]string, len(row))
		for i, c := range row {
			index := (m.offset+r)*perRow + i
			lines, seq, picTop, picRows := m.card(c, index == m.cursor, coverCols, coverRows)
			cells[i] = lines
			if seq != "" {
				placements = append(placements, placement{
					x: left + i*(coverCols+cardGap), y: 2 + top + picTop, rows: picRows, seq: seq,
				})
			}
		}
		for y := range coverRows + cardText {
			if top+y >= height {
				break
			}
			parts := make([]string, len(cells))
			for i := range cells {
				parts[i] = cells[i][y]
			}
			lines[top+y] = margin + strings.Join(parts, gap)
		}
	}
	return lines, placements
}

// card devolve as linhas do card, cada uma com cols colunas, e o Sixel da
// capa com a linha onde ela começa e quantas ocupa.
func (m *libraryModel) card(c *card, selected bool, cols, rows int) (lines []string, seq string, picTop, picRows int) {
	blank := strings.Repeat(" ", cols)
	if pic := m.pics[c.path]; pic != nil {
		pc, pr := pic.size()
		picTop, picRows = rows-pr, pr
		pad := strings.Repeat(" ", (cols-pc)/2)
		for range picTop {
			lines = append(lines, blank)
		}
		for _, line := range pic.lines(0, pr) {
			lines = append(lines, pad+line+strings.Repeat(" ", cols-pc-len(pad)))
		}
		seq = pic.pixels(0, pr)
	} else {
		lines = generatedCover(c.item.Title, c.item.Author, c.comic, cols, rows)
	}

	title := lipgloss.NewStyle().Bold(true)
	bar := blank
	if selected {
		title = title.Foreground(m.pal.accent)
		bar = lipgloss.NewStyle().Foreground(m.pal.accent).Render(strings.Repeat("━", cols))
	}

	lines = append(lines,
		bar,
		fit(title.Render(ansi.Truncate(c.item.Title, cols, "…")), cols),
		fit(chromeStyle.Render(ansi.Truncate(m.subtitle(c), cols, "…")), cols),
		m.progressLine(c, cols),
	)
	return lines, seq, picTop, picRows
}

func (m *libraryModel) subtitle(c *card) string {
	switch {
	case c.err != nil:
		return "não abriu"
	case c.item.Author != "":
		return c.item.Author
	case c.comic && c.item.Pages > 0:
		return fmt.Sprintf("HQ · %d páginas", c.item.Pages)
	case c.comic:
		return "HQ"
	}
	return "Livro"
}

func (m *libraryModel) progressLine(c *card, cols int) string {
	accent := lipgloss.NewStyle().Foreground(m.pal.accent)
	track := lipgloss.NewStyle().Foreground(m.pal.muted)

	percent := m.percent(c)
	label := fmt.Sprintf("%3d%%", percent)
	switch {
	case m.bookState(c) == nil:
		label = "novo"
	case percent >= 100:
		label = "lido"
	}

	width := max(1, cols-5)
	filled := min(width, percent*width/100)
	return accent.Render(strings.Repeat("━", filled)) +
		track.Render(strings.Repeat("━", width-filled)) + " " + accent.Render(label)
}

// generatedCover é a capa dos arquivos sem imagem (ou enquanto ela não
// chega): uma cor tirada do título, com título, autor e o tipo.
func generatedCover(title, author string, isComic bool, cols, rows int) []string {
	h := fnv.New32a()
	h.Write([]byte(title))
	hue := float64(h.Sum32() % 360)

	bg := lipgloss.Color(colorful.Hsl(hue, 0.45, 0.28).Hex())
	spine := lipgloss.Color(colorful.Hsl(hue, 0.45, 0.20).Hex())
	base := lipgloss.NewStyle().Background(bg).Foreground(lipgloss.Color("#F2F2F2"))
	edge := lipgloss.NewStyle().Background(spine).Render(" ")

	inner := max(1, cols-3)
	line := func(text string, style lipgloss.Style) string {
		return edge + style.Width(cols-1).Render(" "+ansi.Truncate(text, inner, "…"))
	}

	kind := "EPUB"
	if isComic {
		kind = "HQ"
	}

	titleLines := strings.Split(ansi.Wrap(title, inner, ""), "\n")
	titleLines = titleLines[:min(len(titleLines), max(1, rows-4))]

	lines := []string{line("", base)}
	for _, t := range titleLines {
		lines = append(lines, line(t, base.Bold(true)))
	}
	for len(lines) < rows-2 {
		lines = append(lines, line("", base))
	}
	lines = append(lines, line(author, base.Faint(true)), line(kind, base.Bold(true)))
	return lines[:rows]
}

// fit completa a linha com espaços até cols colunas.
func fit(s string, cols int) string {
	if w := lipgloss.Width(s); w < cols {
		return s + strings.Repeat(" ", cols-w)
	}
	return s
}

func (m *libraryModel) empty(height int) []string {
	var text []string
	if len(m.cards) == 0 {
		text = []string{
			lipgloss.NewStyle().Bold(true).Render("Sua estante está vazia"),
			"",
			chromeStyle.Render("c  busca e baixa HQs do Internet Archive"),
			chromeStyle.Render("tbook download <título>  baixa livros do Gutenberg"),
			chromeStyle.Render("ou copie EPUB, CBZ e CBR para " + m.cfg.LibraryDir),
		}
	} else {
		msg := "nada nesta aba"
		if m.query != "" {
			msg = fmt.Sprintf("nada encontrado para “%s”", m.query)
		}
		text = []string{chromeStyle.Render(msg)}
	}

	lines := make([]string, height)
	top := max(0, (height-len(text))/2)
	for i, t := range text {
		if top+i < height {
			lines[top+i] = lipgloss.PlaceHorizontal(m.width, lipgloss.Center, t)
		}
	}
	return lines
}

func (m *libraryModel) details() []string {
	c := m.selected()
	if c == nil {
		return []string{"", ""}
	}

	title := " " + lipgloss.NewStyle().Bold(true).Render(c.item.Title)
	if c.item.Author != "" {
		title += chromeStyle.Render(" · " + c.item.Author)
	}

	var info []string
	switch {
	case c.err != nil:
		info = append(info, c.err.Error())
	case c.comic && c.item.Pages > 0:
		info = append(info, fmt.Sprintf("HQ · %d páginas", c.item.Pages))
	case c.comic:
		info = append(info, "HQ")
	default:
		info = append(info, "Livro")
	}
	if b := m.bookState(c); b != nil {
		if pos := b.Position; pos.Total > 0 {
			unit := "capítulo"
			if c.comic {
				unit = "página"
			}
			info = append(info, fmt.Sprintf("%s %d de %d", unit, pos.Chapter+1, pos.Total))
		}
		if b.Seconds >= 60 {
			info = append(info, readingTime(b.Seconds)+" de leitura")
		}
		if !b.LastRead.IsZero() {
			info = append(info, "lido "+sinceText(b.LastRead, time.Now()))
		}
	}
	return []string{title, " " + chromeStyle.Render(strings.Join(info, " · "))}
}

func (m *libraryModel) footer() string {
	if m.filtering {
		return " " + m.filter.View() + chromeStyle.Render("   enter confirma · esc limpa")
	}
	hints := "←↑↓→ navegar · enter ler · / buscar · tab filtro · s ordem · c baixar HQs · q sair"
	if m.width < lipgloss.Width(hints)+2 {
		hints = "enter ler · / buscar · c baixar HQs · q sair"
	}
	if m.status != "" {
		hints = m.status + " · " + hints
	}
	return " " + chromeStyle.Render(hints)
}

func readingTime(seconds int) string {
	if seconds < 3600 {
		return fmt.Sprintf("%d min", seconds/60)
	}
	return fmt.Sprintf("%dh%02d", seconds/3600, seconds%3600/60)
}

// sinceText diz há quanto tempo foi t, do jeito que se fala.
func sinceText(t, now time.Time) string {
	y1, m1, d1 := t.Date()
	y2, m2, d2 := now.Date()
	days := int(time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC).Sub(time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC)).Hours() / 24)
	switch {
	case days <= 0:
		return "hoje"
	case days == 1:
		return "ontem"
	case days < 7:
		return fmt.Sprintf("há %d dias", days)
	case days < 14:
		return "há 1 semana"
	case days < 60:
		return fmt.Sprintf("há %d semanas", days/7)
	}
	return "em " + t.Format("02/01/2006")
}
