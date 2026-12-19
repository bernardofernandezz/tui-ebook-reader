// Package natsort ordena nomes como pessoas esperam: "p2" antes de "p10".
package natsort

import "strings"

// Less compara tratando sequências de dígitos como números. Letras são
// comparadas sem caixa.
func Less(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	for a != "" && b != "" {
		if isDigit(a[0]) && isDigit(b[0]) {
			na, ra := splitNumber(a)
			nb, rb := splitNumber(b)
			if c := compareNumbers(na, nb); c != 0 {
				return c < 0
			}
			a, b = ra, rb
			continue
		}
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		a, b = a[1:], b[1:]
	}
	return len(a) < len(b)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func splitNumber(s string) (num, rest string) {
	i := 0
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	return s[:i], s[i:]
}

// compareNumbers compara dígitos de qualquer tamanho sem converter para int:
// zeros à esquerda são ignorados e, entre iguais, o mais curto vem antes.
func compareNumbers(a, b string) int {
	ta, tb := strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	switch {
	case len(ta) != len(tb):
		return len(ta) - len(tb)
	case ta != tb:
		return strings.Compare(ta, tb)
	default:
		return len(a) - len(b)
	}
}
