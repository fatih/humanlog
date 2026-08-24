package stdiosink

import (
	"io"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"
	"github.com/stretchr/testify/require"
)

func TestDarkFromCOLORFGBG(t *testing.T) {
	tests := []struct {
		in     string
		want   bool
		wantOK bool
	}{
		{"", false, false},
		{"15", false, false},
		{"15;0", true, true},  // white on black
		{"0;15", false, true}, // black on white
		{"0;7", false, true},  // black on silver
		{"7;0", true, true},
		{"0;99", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, ok := darkFromCOLORFGBG(tt.in)
			require.Equal(t, tt.wantOK, ok)
			if ok {
				require.Equal(t, tt.want, got)
			}
		})
	}
}

func TestParseOSC11(t *testing.T) {
	c, ok := parseOSC11("\x1b]11;rgb:f9f9/f5f5/d7d7\x1b\\")
	require.True(t, ok)
	require.False(t, colorIsDark(c), "cream Ghostty-style bg should be light")

	c, ok = parseOSC11("\x1b]11;rgb:0000/0000/0000\a")
	require.True(t, ok)
	require.True(t, colorIsDark(c))

	c, ok = parseOSC11("\x1b]11;rgb:ffff/ffff/ffff\a")
	require.True(t, ok)
	require.False(t, colorIsDark(c))

	_, ok = parseOSC11("not a color")
	require.False(t, ok)
}

func TestColorIsDark(t *testing.T) {
	black, err := colorful.Hex("#000000")
	require.NoError(t, err)
	white, err := colorful.Hex("#ffffff")
	require.NoError(t, err)
	cream, err := colorful.Hex("#f9f5d7")
	require.NoError(t, err)
	require.True(t, colorIsDark(black))
	require.False(t, colorIsDark(white))
	require.False(t, colorIsDark(cream))
}

func TestHasDarkBackgroundPrefersCOLORFGBG(t *testing.T) {
	rd := lipgloss.NewRenderer(io.Discard)
	t.Setenv("COLORFGBG", "0;15")
	require.False(t, hasDarkBackground(rd))
	t.Setenv("COLORFGBG", "15;0")
	require.True(t, hasDarkBackground(rd))
}

func TestInMux(t *testing.T) {
	t.Setenv("TMUX", "")
	t.Setenv("TERM", "xterm-ghostty")
	require.False(t, inMux())

	t.Setenv("TERM", "tmux-256color")
	require.True(t, inMux())

	t.Setenv("TERM", "xterm-256color")
	t.Setenv("TMUX", "/tmp/tmux-501/default,123,0")
	require.True(t, inMux())
}
