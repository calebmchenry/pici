package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func executeCommand(cmd *cobra.Command, args ...string) (string, string, error) {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs(args)

	err := cmd.Execute()
	return stdout.String(), stderr.String(), err
}

func TestRootHelpListsSubcommands(t *testing.T) {
	cmd := NewRootCommand()
	stdout, _, err := executeCommand(cmd, "--help")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	for _, subcommand := range []string{"annotate", "validate", "cat", "upgrade"} {
		if !strings.Contains(stdout, subcommand) {
			t.Fatalf("expected help output to contain %q", subcommand)
		}
	}
}

func TestStubCommandsReturnErrorAndPrintMessage(t *testing.T) {
	testCases := []struct {
		name string
		args []string
	}{
		{name: "validate", args: []string{"validate", "example.pici.json"}},
		{name: "cat", args: []string{"cat", "example.pici.json"}},
		{name: "upgrade", args: []string{"upgrade"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := NewRootCommand()
			_, stderr, err := executeCommand(cmd, tc.args...)
			if !errors.Is(err, errNotImplemented) {
				t.Fatalf("expected errNotImplemented, got %v", err)
			}

			if strings.TrimSpace(stderr) != "not yet implemented" {
				t.Fatalf("expected stderr to be 'not yet implemented', got %q", strings.TrimSpace(stderr))
			}
		})
	}
}

func TestAnnotateParsesFlagsAndDefaults(t *testing.T) {
	originalStartServer := startServer
	t.Cleanup(func() {
		startServer = originalStartServer
	})

	var gotPort int
	startServer = func(port int) error {
		gotPort = port
		return nil
	}

	cmd := NewRootCommand()
	stdout, stderr, err := executeCommand(cmd, "annotate", "--port", "9090", "--out", "./out", "./images")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if gotPort != 9090 {
		t.Fatalf("expected port 9090, got %d", gotPort)
	}

	if !strings.Contains(stdout, "http://localhost:9090") {
		t.Fatalf("expected annotate output to include localhost URL, got %q", stdout)
	}

	if !strings.Contains(stdout, "for ./images") {
		t.Fatalf("expected annotate output to include explicit target, got %q", stdout)
	}

	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}

	gotPort = 0
	cmd = NewRootCommand()
	stdout, stderr, err = executeCommand(cmd, "annotate")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if gotPort != 8080 {
		t.Fatalf("expected default port 8080, got %d", gotPort)
	}

	if !strings.Contains(stdout, "for .") {
		t.Fatalf("expected default target '.', got %q", stdout)
	}

	if strings.TrimSpace(stderr) != "" {
		t.Fatalf("expected empty stderr, got %q", strings.TrimSpace(stderr))
	}
}
