//go:build darwin

package stdiosink

import (
	"os/exec"
	"strings"
)

// hasDarkModeOS queries macOS system appearance preferences.
// Returns true if dark mode is enabled, false otherwise.
// This is useful as a fallback when terminal detection fails (e.g., in tmux/screen).
func hasDarkModeOS() (dark bool, ok bool) {
	cmd := exec.Command("osascript", "-e", "tell application \"System Events\" to tell appearance preferences to get dark mode")
	output, err := cmd.Output()
	if err != nil {
		return false, false
	}
	result := strings.TrimSpace(string(output))
	return result == "true", true
}
