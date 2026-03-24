package cli

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

var openBrowser = launchBrowser

func shouldAutoOpen() bool {
	if _, exists := os.LookupEnv("CI"); exists {
		return false
	}
	if os.Getenv("PICI_NO_OPEN") == "1" {
		return false
	}

	if runtime.GOOS == "linux" {
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			return false
		}
		if _, exists := os.LookupEnv("SSH_CLIENT"); exists {
			return false
		}
		if _, exists := os.LookupEnv("SSH_TTY"); exists {
			return false
		}
	}

	return true
}

func launchBrowser(url string) error {
	launcher := os.Getenv("BROWSER")
	if launcher == "" {
		switch runtime.GOOS {
		case "darwin":
			launcher = "open"
		case "linux":
			launcher = "xdg-open"
		case "windows":
			return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		default:
			return fmt.Errorf("unsupported platform %q", runtime.GOOS)
		}
	}

	return exec.Command(launcher, url).Start()
}
