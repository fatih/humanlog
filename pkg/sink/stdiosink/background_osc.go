//go:build unix

package stdiosink

import (
	"os"
	"time"

	"golang.org/x/term"
)

const osc11Timeout = 150 * time.Millisecond

func darkFromOSC11() (bool, bool) {
	f, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return false, false
	}
	defer f.Close()

	fd := int(f.Fd())
	if !term.IsTerminal(fd) {
		return false, false
	}

	state, err := term.GetState(fd)
	if err != nil {
		return false, false
	}
	defer func() { _ = term.Restore(fd, state) }()

	if _, err := term.MakeRaw(fd); err != nil {
		return false, false
	}

	_ = f.SetReadDeadline(time.Now().Add(osc11Timeout))
	if _, err := f.Write([]byte("\x1b]11;?\x1b\\")); err != nil {
		return false, false
	}

	buf := make([]byte, 0, 64)
	one := make([]byte, 1)
	for {
		n, err := f.Read(one)
		if err != nil || n == 0 {
			return false, false
		}
		buf = append(buf, one[0])
		if one[0] == '\a' || (len(buf) >= 2 && buf[len(buf)-2] == 0x1b && buf[len(buf)-1] == '\\') {
			break
		}
		if len(buf) > 64 {
			return false, false
		}
	}
	c, ok := parseOSC11(string(buf))
	if !ok {
		return false, false
	}
	return colorIsDark(c), true
}
