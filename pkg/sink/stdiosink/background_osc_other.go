//go:build !unix

package stdiosink

func darkFromOSC11() (bool, bool) {
	return false, false
}
