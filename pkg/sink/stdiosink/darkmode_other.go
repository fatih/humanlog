//go:build !darwin

package stdiosink

// hasDarkModeOS is a stub for non-macOS platforms.
// Returns ok=false to indicate OS-level dark mode detection is not available.
func hasDarkModeOS() (dark bool, ok bool) {
	return false, false
}
