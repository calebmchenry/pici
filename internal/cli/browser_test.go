package cli

import (
	"os"
	"os/exec"
	"runtime"
	"testing"
)

func TestShouldAutoOpen_CI(t *testing.T) {
	unsetEnvForTest(t, "CI", "PICI_NO_OPEN", "SSH_CLIENT", "SSH_TTY", "DISPLAY", "WAYLAND_DISPLAY")
	if runtime.GOOS == "linux" {
		t.Setenv("DISPLAY", ":0")
	}
	t.Setenv("CI", "true")

	if shouldAutoOpen() {
		t.Fatal("expected auto-open to be disabled when CI is set")
	}
}

func TestShouldAutoOpen_PiciNoOpen(t *testing.T) {
	unsetEnvForTest(t, "CI", "PICI_NO_OPEN", "SSH_CLIENT", "SSH_TTY", "DISPLAY", "WAYLAND_DISPLAY")
	if runtime.GOOS == "linux" {
		t.Setenv("DISPLAY", ":0")
	}
	t.Setenv("PICI_NO_OPEN", "1")

	if shouldAutoOpen() {
		t.Fatal("expected auto-open to be disabled when PICI_NO_OPEN=1")
	}
}

func TestShouldAutoOpen_HeadlessLinux(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux-only behavior")
	}

	unsetEnvForTest(t, "CI", "PICI_NO_OPEN", "SSH_CLIENT", "SSH_TTY", "DISPLAY", "WAYLAND_DISPLAY")
	if shouldAutoOpen() {
		t.Fatal("expected auto-open to be disabled in headless linux session")
	}
}

func TestShouldAutoOpen_SSH(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux-only behavior")
	}

	unsetEnvForTest(t, "CI", "PICI_NO_OPEN", "SSH_CLIENT", "SSH_TTY", "DISPLAY", "WAYLAND_DISPLAY")
	t.Setenv("DISPLAY", ":0")
	t.Setenv("SSH_CLIENT", "127.0.0.1")

	if shouldAutoOpen() {
		t.Fatal("expected auto-open to be disabled for SSH sessions")
	}
}

func TestShouldAutoOpen_WaylandOnly(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux-only behavior")
	}

	unsetEnvForTest(t, "CI", "PICI_NO_OPEN", "SSH_CLIENT", "SSH_TTY", "DISPLAY", "WAYLAND_DISPLAY")
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")

	if !shouldAutoOpen() {
		t.Fatal("expected auto-open to be enabled with WAYLAND_DISPLAY only")
	}
}

func TestShouldAutoOpen_Default(t *testing.T) {
	unsetEnvForTest(t, "CI", "PICI_NO_OPEN", "SSH_CLIENT", "SSH_TTY", "DISPLAY", "WAYLAND_DISPLAY")
	if runtime.GOOS == "linux" {
		t.Setenv("DISPLAY", ":0")
	}

	if !shouldAutoOpen() {
		t.Fatal("expected auto-open to be enabled by default")
	}
}

func TestLaunchBrowser_RespectsEnvVar(t *testing.T) {
	unsetEnvForTest(t, "BROWSER")
	if _, err := exec.LookPath("echo"); err != nil {
		t.Skipf("echo binary unavailable: %v", err)
	}
	t.Setenv("BROWSER", "echo")

	if err := launchBrowser("http://localhost:8080"); err != nil {
		t.Fatalf("expected launchBrowser to succeed with BROWSER override: %v", err)
	}
}

func TestLaunchBrowser_MissingBinary(t *testing.T) {
	unsetEnvForTest(t, "BROWSER")
	t.Setenv("BROWSER", "pici-browser-definitely-missing")

	if err := launchBrowser("http://localhost:8080"); err == nil {
		t.Fatal("expected launchBrowser to fail when BROWSER binary is missing")
	}
}

func unsetEnvForTest(t *testing.T, keys ...string) {
	t.Helper()

	original := map[string]*string{}
	for _, key := range keys {
		if value, ok := os.LookupEnv(key); ok {
			copy := value
			original[key] = &copy
		} else {
			original[key] = nil
		}

		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
	}

	t.Cleanup(func() {
		for _, key := range keys {
			value := original[key]
			if value == nil {
				_ = os.Unsetenv(key)
				continue
			}

			_ = os.Setenv(key, *value)
		}
	})
}
