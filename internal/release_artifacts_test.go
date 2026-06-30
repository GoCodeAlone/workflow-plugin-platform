package internal

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"os"
	"os/exec"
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

func TestCIWorkflowRunsInstalledLayoutPluginTest(t *testing.T) {
	workflow, err := os.ReadFile(repoFile(t, filepath.Join(".github", "workflows", "ci.yml")))
	if err != nil {
		t.Fatalf("read CI workflow: %v", err)
	}
	content := string(workflow)
	for _, want := range []string{
		"layout=\"${RUNNER_TEMP}/workflow-plugin-platform-layout/workflow-plugin-platform\"",
		"cp bin/workflow-plugin-platform \"$layout/workflow-plugin-platform\"",
		"cp plugin.json \"$layout/plugin.json\"",
		"go run github.com/GoCodeAlone/workflow/cmd/wfctl@v0.83.3 plugin test \"$layout\"",
	} {
		if !strings.Contains(content, want) {
			t.Fatalf("CI workflow missing installed-layout command fragment %q", want)
		}
	}
}

func TestReleaseWorkflowRunsGeneratedArtifactVerifier(t *testing.T) {
	if _, err := os.Stat(repoFile(t, filepath.Join("scripts", "verify-release-artifacts.sh"))); err != nil {
		t.Fatalf("release artifact verifier script is missing: %v", err)
	}
	workflow, err := os.ReadFile(repoFile(t, filepath.Join(".github", "workflows", "release.yml")))
	if err != nil {
		t.Fatalf("read release workflow: %v", err)
	}
	if !strings.Contains(string(workflow), "scripts/verify-release-artifacts.sh") {
		t.Fatalf("release workflow must verify generated dist/artifacts.json against plugin.json downloads")
	}
}

func TestReleaseWorkflowUsesHostedRunners(t *testing.T) {
	workflow, err := os.ReadFile(repoFile(t, filepath.Join(".github", "workflows", "release.yml")))
	if err != nil {
		t.Fatalf("read release workflow: %v", err)
	}
	content := string(workflow)
	if strings.Contains(content, "self-hosted") {
		t.Fatalf("release workflow must not require self-hosted runners; repo has no self-hosted runners")
	}
	if !strings.Contains(content, "runs-on: ubuntu-latest") {
		t.Fatalf("release workflow must use GitHub-hosted ubuntu-latest runners")
	}
}

func TestReleaseWorkflowDispatchesActualPluginName(t *testing.T) {
	manifestBytes, err := os.ReadFile(repoFile(t, "plugin.json"))
	if err != nil {
		t.Fatalf("read plugin.json: %v", err)
	}
	var manifest struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatalf("parse plugin.json: %v", err)
	}
	workflow, err := os.ReadFile(repoFile(t, filepath.Join(".github", "workflows", "release.yml")))
	if err != nil {
		t.Fatalf("read release workflow: %v", err)
	}
	want := `{"plugin": "` + manifest.Name + `", "tag": "${{ github.ref_name }}"}`
	if !strings.Contains(string(workflow), want) {
		t.Fatalf("release workflow dispatch payload must identify plugin %q", manifest.Name)
	}
}

func TestReleaseArtifactVerifierRejectsMismatchedArchivePath(t *testing.T) {
	tmp := t.TempDir()
	pluginPath := filepath.Join(tmp, "plugin.json")
	archivePath := filepath.Join(tmp, "wrong-name.tar.gz")
	artifactsPath := filepath.Join(tmp, "artifacts.json")

	plugin := `{"downloads":[{"url":"https://github.com/GoCodeAlone/workflow-plugin-platform/releases/latest/download/workflow-plugin-platform_linux_amd64.tar.gz"}]}`
	if err := os.WriteFile(pluginPath, []byte(plugin), 0o644); err != nil {
		t.Fatalf("write plugin fixture: %v", err)
	}
	writeTarGzWithPluginJSON(t, archivePath)
	artifacts := `[{"type":"Archive","name":"workflow-plugin-platform_linux_amd64.tar.gz","path":"` + filepath.ToSlash(archivePath) + `"}]`
	if err := os.WriteFile(artifactsPath, []byte(artifacts), 0o644); err != nil {
		t.Fatalf("write artifacts fixture: %v", err)
	}

	cmd := exec.Command("sh", repoFile(t, filepath.Join("scripts", "verify-release-artifacts.sh")), pluginPath, artifactsPath)
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("verifier succeeded with mismatched archive path; output=%s", output)
	}
	if !strings.Contains(string(output), "missing release archives") {
		t.Fatalf("verifier output = %q, want missing archive error", output)
	}
}

func TestReleaseArtifactVerifierRejectsUnsupportedArchiveExtension(t *testing.T) {
	tmp := t.TempDir()
	pluginPath := filepath.Join(tmp, "plugin.json")
	archivePath := filepath.Join(tmp, "workflow-plugin-platform_linux_amd64.tgz")
	artifactsPath := filepath.Join(tmp, "artifacts.json")

	plugin := `{"downloads":[{"url":"https://github.com/GoCodeAlone/workflow-plugin-platform/releases/latest/download/workflow-plugin-platform_linux_amd64.tgz"}]}`
	if err := os.WriteFile(pluginPath, []byte(plugin), 0o644); err != nil {
		t.Fatalf("write plugin fixture: %v", err)
	}
	writeTarGzWithPluginJSON(t, archivePath)
	artifacts := `[{"type":"Archive","name":"workflow-plugin-platform_linux_amd64.tgz","path":"` + filepath.ToSlash(archivePath) + `"}]`
	if err := os.WriteFile(artifactsPath, []byte(artifacts), 0o644); err != nil {
		t.Fatalf("write artifacts fixture: %v", err)
	}

	cmd := exec.Command("sh", repoFile(t, filepath.Join("scripts", "verify-release-artifacts.sh")), pluginPath, artifactsPath)
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("verifier succeeded with unsupported archive extension; output=%s", output)
	}
	if !strings.Contains(string(output), "unsupported archive extension") {
		t.Fatalf("verifier output = %q, want unsupported extension error", output)
	}
}

func TestReleaseArtifactVerifierRejectsMissingArchivePath(t *testing.T) {
	tmp := t.TempDir()
	pluginPath := filepath.Join(tmp, "plugin.json")
	artifactsPath := filepath.Join(tmp, "artifacts.json")

	plugin := `{"downloads":[{"url":"https://github.com/GoCodeAlone/workflow-plugin-platform/releases/latest/download/workflow-plugin-platform_linux_amd64.tar.gz"}]}`
	if err := os.WriteFile(pluginPath, []byte(plugin), 0o644); err != nil {
		t.Fatalf("write plugin fixture: %v", err)
	}
	artifacts := `[{"type":"Archive","name":"workflow-plugin-platform_linux_amd64.tar.gz","path":"` + filepath.ToSlash(filepath.Join(tmp, "workflow-plugin-platform_linux_amd64.tar.gz")) + `"}]`
	if err := os.WriteFile(artifactsPath, []byte(artifacts), 0o644); err != nil {
		t.Fatalf("write artifacts fixture: %v", err)
	}

	cmd := exec.Command("sh", repoFile(t, filepath.Join("scripts", "verify-release-artifacts.sh")), pluginPath, artifactsPath)
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("verifier succeeded with missing archive path; output=%s", output)
	}
	if !strings.Contains(string(output), "archive file does not exist") {
		t.Fatalf("verifier output = %q, want missing archive error", output)
	}
}

func TestReleaseArtifactVerifierAcceptsGeneratedArchiveFixture(t *testing.T) {
	tmp := t.TempDir()
	pluginPath := filepath.Join(tmp, "plugin.json")
	archivePath := filepath.Join(tmp, "workflow-plugin-platform_linux_amd64.tar.gz")
	artifactsPath := filepath.Join(tmp, "artifacts.json")

	plugin := `{"downloads":[{"url":"https://github.com/GoCodeAlone/workflow-plugin-platform/releases/latest/download/workflow-plugin-platform_linux_amd64.tar.gz"}]}`
	if err := os.WriteFile(pluginPath, []byte(plugin), 0o644); err != nil {
		t.Fatalf("write plugin fixture: %v", err)
	}
	writeTarGzWithPluginJSON(t, archivePath)
	artifacts := `[{"type":"Archive","name":"workflow-plugin-platform_linux_amd64.tar.gz","path":"` + filepath.ToSlash(archivePath) + `"}]`
	if err := os.WriteFile(artifactsPath, []byte(artifacts), 0o644); err != nil {
		t.Fatalf("write artifacts fixture: %v", err)
	}

	cmd := exec.Command("sh", repoFile(t, filepath.Join("scripts", "verify-release-artifacts.sh")), pluginPath, artifactsPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("verifier failed: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "verified release archives") {
		t.Fatalf("verifier output = %q, want success message", output)
	}
}

func writeTarGzWithPluginJSON(t *testing.T, path string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create tar.gz fixture: %v", err)
	}
	defer file.Close()

	gz := gzip.NewWriter(file)
	defer gz.Close()
	tw := tar.NewWriter(gz)
	defer tw.Close()

	content := []byte(`{"name":"workflow-plugin-platform"}`)
	if err := tw.WriteHeader(&tar.Header{Name: "plugin.json", Mode: 0o644, Size: int64(len(content))}); err != nil {
		t.Fatalf("write tar header: %v", err)
	}
	if _, err := tw.Write(content); err != nil {
		t.Fatalf("write tar content: %v", err)
	}
}
