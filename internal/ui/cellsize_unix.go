//go:build unix

package ui

import (
	"os"

	"golang.org/x/sys/unix"
)

// terminalCellSize pergunta ao terminal o tamanho da janela em pixels.
func terminalCellSize() cellSize {
	ws, err := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ)
	if err != nil || ws.Xpixel == 0 || ws.Ypixel == 0 || ws.Col == 0 || ws.Row == 0 {
		return fallbackCell
	}
	return cellSize{w: int(ws.Xpixel / ws.Col), h: int(ws.Ypixel / ws.Row)}
}
