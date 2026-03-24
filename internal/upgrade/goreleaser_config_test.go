package upgrade

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestGoReleaserBeforeHooksPrepareEmbeddedSchema(t *testing.T) {
	t.Parallel()

	config := loadGoReleaserConfig(t)
	expectedHooks := []string{
		"- mkdir -p internal/schema",
		"- cp pici.schema.json internal/schema/pici.schema.json",
		"- npm ci --prefix web",
		"- npm run --prefix web build",
	}

	lastIndex := -1
	for _, hook := range expectedHooks {
		index := strings.Index(config, hook)
		if index < 0 {
			t.Fatalf("expected goreleaser hook %q in .goreleaser.yaml", hook)
		}
		if index <= lastIndex {
			t.Fatalf("expected hook %q to appear after prior hooks", hook)
		}
		lastIndex = index
	}
}

func TestGoReleaserArchiveContractMatchesUpgrade(t *testing.T) {
	t.Parallel()

	config := loadGoReleaserConfig(t)

	if !strings.Contains(config, `name_template: "{{ .ProjectName }}_{{ .Os }}_{{ .Arch }}"`) {
		t.Fatal("expected .goreleaser.yaml archive template to match pici_{os}_{arch}")
	}

	if !strings.Contains(config, "checksum:\n  name_template: checksums.txt") {
		t.Fatal("expected .goreleaser.yaml checksum template checksums.txt")
	}
}

func loadGoReleaserConfig(t *testing.T) string {
	t.Helper()

	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test filename via runtime.Caller")
	}

	repoRoot := filepath.Join(filepath.Dir(currentFile), "..", "..")
	configPath := filepath.Join(repoRoot, ".goreleaser.yaml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read %s: %v", configPath, err)
	}

	return string(data)
}
