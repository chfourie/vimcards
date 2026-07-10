package web

import (
	"fmt"
	"math/rand/v2"
	"os/exec"
	"runtime"
)

// openBrowser opens url in the user's default browser. The server keeps
// serving regardless of the outcome, so a failure here is advisory.
func openBrowser(url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", url).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	default:
		if _, err := exec.LookPath("xdg-open"); err != nil {
			return fmt.Errorf("xdg-open not found")
		}
		return exec.Command("xdg-open", url).Start()
	}
}

// newRandSource returns a freshly seeded random source for a new session,
// matching how the TUI seeds its drills. Sessions constructed by tests would
// inject their own source into core directly (per the PRD, this HTTP layer
// itself is a thin view and stays untested).
func newRandSource() rand.Source {
	return rand.NewPCG(rand.Uint64(), rand.Uint64())
}
