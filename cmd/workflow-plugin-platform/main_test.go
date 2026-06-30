package main

import "testing"

func TestEmbeddedManifest(t *testing.T) {
	manifest := embeddedManifest()

	if manifest.Name != "workflow-plugin-platform" {
		t.Fatalf("Name = %q, want workflow-plugin-platform", manifest.Name)
	}
	if manifest.Version != "0.0.0" {
		t.Fatalf("Version = %q, want 0.0.0", manifest.Version)
	}
	if manifest.Description == "" {
		t.Fatal("Description is empty")
	}
	if manifest.MinEngineVersion != "0.83.3" {
		t.Fatalf("MinEngineVersion = %q, want 0.83.3", manifest.MinEngineVersion)
	}
	if len(manifest.ModuleTypes) == 0 {
		t.Fatal("ModuleTypes is empty")
	}
	if len(manifest.StepTypes) == 0 {
		t.Fatal("StepTypes is empty")
	}
}
