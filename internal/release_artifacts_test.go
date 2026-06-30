package internal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func repoFile(t *testing.T, name string) string {
	t.Helper()
	candidates := []string{filepath.Join(".worktrees", "platform-intent", name), name, filepath.Join("..", name)}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	t.Fatalf("could not locate %s", name)
	return ""
}

func TestPluginDownloadBasenamesMatchGoReleaserTemplate(t *testing.T) {
	manifestBytes, err := os.ReadFile(repoFile(t, "plugin.json"))
	if err != nil {
		t.Fatalf("read plugin.json: %v", err)
	}
	var manifest struct {
		Downloads []struct {
			OS   string `json:"os"`
			Arch string `json:"arch"`
			URL  string `json:"url"`
		} `json:"downloads"`
	}
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatalf("parse plugin.json: %v", err)
	}

	goreleaser, err := os.ReadFile(repoFile(t, ".goreleaser.yml"))
	if err != nil {
		t.Fatalf("read .goreleaser.yml: %v", err)
	}
	content := string(goreleaser)
	archiveTemplate := "name_template: \"{{ .ProjectName }}_{{ .Os }}_{{ .Arch }}\""
	if !strings.Contains(content, archiveTemplate) {
		t.Fatalf("archive name_template does not match stable download basename convention")
	}
	hasWindowsDownload := false
	for _, download := range manifest.Downloads {
		if download.OS == "windows" {
			hasWindowsDownload = true
		}
	}
	if strings.Contains(content, "- windows") && !hasWindowsDownload {
		t.Fatalf("GoReleaser builds Windows archives but plugin.json does not advertise Windows downloads")
	}
	if !strings.Contains(content, "files:") || !strings.Contains(content, "- plugin.json") {
		t.Fatalf("GoReleaser archive must include plugin.json for wfctl archive install")
	}

	for _, download := range manifest.Downloads {
		want := "workflow-plugin-platform_" + download.OS + "_" + download.Arch
		if download.OS == "windows" {
			want += ".zip"
		} else {
			want += ".tar.gz"
		}
		if got := filepath.Base(download.URL); got != want {
			t.Fatalf("download URL basename = %q, want %q", got, want)
		}
	}
}
