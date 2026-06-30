package internal

import (
	"context"
	"strings"
	"testing"

	platformv1 "github.com/GoCodeAlone/workflow-plugin-platform/proto/gen/platform/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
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

func TestCreateTypedStepAcceptsRepresentativePlatformTypes(t *testing.T) {
	plugin := &platformPlugin{}
	cases := []struct {
		name     string
		stepType string
		config   proto.Message
	}{
		{name: "iac", stepType: "step.iac_plan", config: &platformv1.IaCStepConfig{Module: "tofu", Resource: "module.app"}},
		{name: "app", stepType: "step.app_deploy", config: &platformv1.AppStepConfig{Module: "apps", App: "api"}},
		{name: "region", stepType: "step.region_promote", config: &platformv1.RegionStepConfig{Module: "regions"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			packed, err := anypb.New(tc.config)
			if err != nil {
				t.Fatalf("pack typed config: %v", err)
			}
			step, err := plugin.CreateTypedStep(tc.stepType, tc.name, packed)
			if err != nil {
				t.Fatalf("CreateTypedStep returned error: %v", err)
			}
			_, err = step.Execute(context.Background(), nil, nil, nil, nil, nil)
			if err == nil || !strings.Contains(err.Error(), "typed_input") {
				t.Fatalf("legacy Execute error = %v, want typed_input requirement", err)
			}
		})
	}
}

func TestTypedIaCIntentOutputUsesDryRunSemantics(t *testing.T) {
	out := platformIntentOutput("plan", "step.iac_plan", map[string]any{"module": "tofu", "resource": "module.app"})
	msg := typedIntentMessage(out)

	if out["status"] != "planned" || out["operation"] != "plan" {
		t.Fatalf("out = %#v, want planned iac plan", out)
	}
	if !strings.Contains(msg, "external_effect=none") {
		t.Fatalf("message = %q, want external_effect=none", msg)
	}
	assertNoTypedPlaceholder(t, msg)
}

func TestTypedAppIntentOutputUsesDryRunSemantics(t *testing.T) {
	out := platformIntentOutput("deploy", "step.app_deploy", map[string]any{"module": "apps", "app": "api"})
	msg := typedIntentMessage(out)

	if out["status"] != "planned" || out["operation"] != "deploy" {
		t.Fatalf("out = %#v, want planned app deploy", out)
	}
	if out["external_effect"] != "none" {
		t.Fatalf("external_effect = %#v, want none", out["external_effect"])
	}
	if !strings.Contains(msg, "external_effect=none") {
		t.Fatalf("message = %q, want external_effect=none", msg)
	}
	assertNoTypedPlaceholder(t, msg)
}

func TestTypedRegionIntentOutputUsesDryRunSemantics(t *testing.T) {
	out := platformIntentOutput("promote", "step.region_promote", map[string]any{"module": "regions", "resource": "sfo3"})
	msg := typedIntentMessage(out)

	if out["status"] != "planned" || out["operation"] != "promote" {
		t.Fatalf("out = %#v, want planned region promote", out)
	}
	if out["external_effect"] != "none" {
		t.Fatalf("external_effect = %#v, want none", out["external_effect"])
	}
	if !strings.Contains(msg, "external_effect=none") {
		t.Fatalf("message = %q, want external_effect=none", msg)
	}
	assertNoTypedPlaceholder(t, msg)
}

func assertNoTypedPlaceholder(t *testing.T, text string) {
	t.Helper()
	lower := strings.ToLower(text)
	if strings.Contains(lower, "todo") || strings.Contains(lower, "not yet implemented") {
		t.Fatalf("placeholder text found: %q", text)
	}
}
