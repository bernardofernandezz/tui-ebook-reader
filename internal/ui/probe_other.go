//go:build !linux

package ui

// querySixel só consulta o terminal no Linux; nos outros sistemas vale a
// detecção pelas variáveis de ambiente.
func querySixel() bool { return false }
