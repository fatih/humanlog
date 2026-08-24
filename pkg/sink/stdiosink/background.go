package stdiosink

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"
)

// xterm's first 16 colors, used to interpret COLORFGBG.
var ansi16 = [16]string{
	"#000000", "#800000", "#008000", "#808000",
	"#000080", "#800080", "#008080", "#c0c0c0",
	"#808080", "#ff0000", "#00ff00", "#ffff00",
	"#0000ff", "#ff00ff", "#00ffff", "#ffffff",
}

// hasDarkBackground decides the auto palette.
//
// lipgloss/termenv skip OSC 11 when TERM is tmux-* / screen-* (they assume a
// multiplexer cannot answer) and then default the background to black. That
// picks DefaultDarkTheme on a light terminal. We ask in this order instead:
//  1. COLORFGBG, if the user or the multiplexer set it
//  2. inside tmux/screen on macOS, AppleInterfaceStyle (tmux-dark-notify
//     already tracks this; tmux's own OSC 11 reports its default, not the
//     outer terminal)
//  3. OSC 11 on /dev/tty (the outer terminal, outside tmux)
//  4. lipgloss, which still defaults to dark when it knows nothing
func hasDarkBackground(rd *lipgloss.Renderer) bool {
	if dark, ok := darkFromCOLORFGBG(os.Getenv("COLORFGBG")); ok {
		return dark
	}
	if inMux() {
		if dark, ok := darkFromAppleAppearance(); ok {
			return dark
		}
	}
	if dark, ok := darkFromOSC11(); ok {
		return dark
	}
	return rd.HasDarkBackground()
}

func inMux() bool {
	if os.Getenv("TMUX") != "" {
		return true
	}
	term := os.Getenv("TERM")
	return strings.HasPrefix(term, "tmux") || strings.HasPrefix(term, "screen")
}

func darkFromCOLORFGBG(v string) (bool, bool) {
	if v == "" || !strings.Contains(v, ";") {
		return false, false
	}
	parts := strings.Split(v, ";")
	bg, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil || bg < 0 || bg >= len(ansi16) {
		return false, false
	}
	c, err := colorful.Hex(ansi16[bg])
	if err != nil {
		return false, false
	}
	return colorIsDark(c), true
}

func darkFromAppleAppearance() (bool, bool) {
	if runtime.GOOS != "darwin" {
		return false, false
	}
	out, err := exec.Command("defaults", "read", "-g", "AppleInterfaceStyle").Output()
	if err != nil {
		// The key is missing in Light Mode.
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 1 {
			return false, true
		}
		return false, false
	}
	return strings.EqualFold(strings.TrimSpace(string(out)), "Dark"), true
}

func colorIsDark(c colorful.Color) bool {
	_, _, l := c.Hsl()
	return l < 0.5
}

func parseOSC11(resp string) (colorful.Color, bool) {
	resp = strings.TrimPrefix(resp, "\x1b]")
	resp = strings.TrimSuffix(resp, "\a")
	resp = strings.TrimSuffix(resp, "\x1b\\")
	_, rest, ok := strings.Cut(resp, ";rgb:")
	if !ok {
		return colorful.Color{}, false
	}
	parts := strings.Split(rest, "/")
	if len(parts) != 3 {
		return colorful.Color{}, false
	}
	hex := "#"
	for _, p := range parts {
		if len(p) < 2 {
			return colorful.Color{}, false
		}
		hex += p[:2]
	}
	c, err := colorful.Hex(hex)
	if err != nil {
		return colorful.Color{}, false
	}
	return c, true
}
