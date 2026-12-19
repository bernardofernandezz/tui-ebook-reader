//go:build !unix

package ui

func terminalCellSize() cellSize { return fallbackCell }
