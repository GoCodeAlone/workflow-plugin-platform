package internal

import (
	"strings"
	"testing"

	platformv1 "github.com/GoCodeAlone/workflow-plugin-platform/proto/gen/platform/v1"
)

func TestProtoToMapPreservesValidationCriticalDefaults(t *testing.T) {
	m, err := protoToMap(&platformv1.AutoscalingConfig{MinCapacity: 5})
	if err != nil {
		t.Fatalf("protoToMap returned error: %v", err)
	}
	if _, ok := m["max_capacity"]; !ok {
		t.Fatalf("max_capacity default missing from protoToMap output: %#v", m)
	}
}

func TestTypedTemplateIntentOutput(t *testing.T) {
	out := typedTemplateIntentOutput("render", "step.platform_template", &platformv1.PlatformTemplateStepConfig{
		Template: "hello {{name}} {{missing}}",
		Vars:     map[string]string{"name": "platform"},
	}, &platformv1.PlatformTemplateStepInput{})

	if out.GetStatus() != "rendered" {
		t.Fatalf("status = %q, want rendered", out.GetStatus())
	}
	if out.GetRendered() != "hello platform " {
		t.Fatalf("rendered = %q", out.GetRendered())
	}
	assertNoTypedPlaceholder(t, out.GetRendered())
}

func TestTypedK8sIntentOutput(t *testing.T) {
	out := typedK8sIntentOutput("deploy", "step.k8s_apply", &platformv1.K8SStepConfig{Module: "cluster", Resource: "deployment/api"})

	if out.GetStatus() != "planned" {
		t.Fatalf("status = %q, want planned", out.GetStatus())
	}
	if !strings.Contains(out.GetMessage(), "external_effect=none") {
		t.Fatalf("message = %q, want external_effect=none", out.GetMessage())
	}
	assertNoTypedPlaceholder(t, out.GetMessage())
}

func TestTypedDOIntentOutputPointsAtProviderPlugin(t *testing.T) {
	out := typedDOIntentOutput("deploy", "step.do_deploy", &platformv1.DOStepConfig{Module: "do", AppId: "app-1"})

	if out.GetStatus() != "planned" {
		t.Fatalf("status = %q, want planned", out.GetStatus())
	}
	if !strings.Contains(out.GetMessage(), "workflow-plugin-digitalocean") {
		t.Fatalf("message = %q, want provider plugin pointer", out.GetMessage())
	}
	assertNoTypedPlaceholder(t, out.GetMessage())
}

func assertNoTypedPlaceholder(t *testing.T, text string) {
	t.Helper()
	lower := strings.ToLower(text)
	if strings.Contains(lower, "todo") || strings.Contains(lower, "not yet implemented") {
		t.Fatalf("placeholder text found: %q", text)
	}
}
