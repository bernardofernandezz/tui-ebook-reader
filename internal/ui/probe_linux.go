package ui

import (
	"os"
	"time"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// querySixel pergunta ao terminal os atributos do dispositivo (DA1) e diz se
// a resposta anuncia Sixel. Terminais que não respondem a tempo contam como
// sem Sixel.
func querySixel() bool {
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		return false
	}
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return false
	}
	defer tty.Close()

	fd := int(tty.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return false
	}
	defer term.Restore(fd, state)

	if _, err := tty.WriteString(queryDA1); err != nil {
		return false
	}

	var resp []byte
	buf := make([]byte, 128)
	deadline := time.Now().Add(time.Second)
	for {
		wait := int(time.Until(deadline).Milliseconds())
		if wait <= 0 {
			return false
		}
		n, err := unix.Poll([]unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}, wait)
		if err == unix.EINTR {
			continue
		}
		if err != nil || n == 0 {
			return false
		}
		n, err = tty.Read(buf)
		if err != nil {
			return false
		}
		resp = append(resp, buf[:n]...)
		if attrs, ok := parseDA1(resp); ok {
			return hasSixel(attrs)
		}
	}
}
