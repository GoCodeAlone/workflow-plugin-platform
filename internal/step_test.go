package internal

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestGenericStepRendersPlatformTemplate(t *testing.T) {
	step := newGenericStep("render", "step.platform_template", map[string]any{
		"template": "deploy {{app}} to {{region}} with {{missing}}",
		"vars": map[string]any{
			"app": "api",
		},
	})

	result, err := step.Execute(context.Background(), nil, nil, nil, nil, map[string]any{
		"vars": map[string]any{"region": "sfo3"},
	})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if result.Output["status"] != "rendered" {
		t.Fatalf("status = %#v, want rendered", result.Output["status"])
	}
	if result.Output["rendered"] != "deploy api to sfo3 with " {
		t.Fatalf("rendered = %#v", result.Output["rendered"])
	}
	missing := result.Output["missing_vars"].([]string)
	if len(missing) != 1 || missing[0] != "missing" {
		t.Fatalf("missing_vars = %#v, want [missing]", missing)
	}
	assertNoTodoOutput(t, result.Output)
}

func TestGenericStepReturnsIntentOnlyOutputForMutationShapedStep(t *testing.T) {
	step := newGenericStep("deploy", "step.do_deploy", map[string]any{"module": "do", "app_id": "app-1"})

	result, err := step.Execute(context.Background(), nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if result.Output["status"] != "planned" {
		t.Fatalf("status = %#v, want planned", result.Output["status"])
	}
	if result.Output["operation"] != "deploy" {
		t.Fatalf("operation = %#v, want deploy", result.Output["operation"])
	}
	if result.Output["external_effect"] != "none" {
		t.Fatalf("external_effect = %#v, want none", result.Output["external_effect"])
	}
	if result.Output["provider_plugin"] != "workflow-plugin-digitalocean" {
		t.Fatalf("provider_plugin = %#v", result.Output["provider_plugin"])
	}
	assertNoTodoOutput(t, result.Output)
}

func TestGenericStepReturnsStatusOutput(t *testing.T) {
	step := newGenericStep("status", "step.k8s_status", map[string]any{"module": "cluster", "resource": "deployment/api"})

	result, err := step.Execute(context.Background(), nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if result.Output["status"] != "observed" {
		t.Fatalf("status = %#v, want observed", result.Output["status"])
	}
	if result.Output["operation"] != "status" {
		t.Fatalf("operation = %#v, want status", result.Output["operation"])
	}
	assertNoTodoOutput(t, result.Output)
}

func TestGenericStepReturnsRepresentativePlanApplyDestroyOutputs(t *testing.T) {
	cases := []struct {
		name      string
		stepType  string
		operation string
		status    string
	}{
		{name: "plan", stepType: "step.k8s_plan", operation: "plan", status: "planned"},
		{name: "apply", stepType: "step.k8s_apply", operation: "apply", status: "planned"},
		{name: "destroy", stepType: "step.k8s_destroy", operation: "destroy", status: "planned"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			step := newGenericStep(tc.name, tc.stepType, map[string]any{"module": "cluster", "resource": "deployment/api"})
			result, err := step.Execute(context.Background(), nil, nil, nil, nil, nil)
			if err != nil {
				t.Fatalf("Execute returned error: %v", err)
			}
			if result.Output["operation"] != tc.operation {
				t.Fatalf("operation = %#v, want %s", result.Output["operation"], tc.operation)
			}
			if result.Output["status"] != tc.status {
				t.Fatalf("status = %#v, want %s", result.Output["status"], tc.status)
			}
			if result.Output["external_effect"] != "none" {
				t.Fatalf("external_effect = %#v, want none", result.Output["external_effect"])
			}
			assertNoTodoOutput(t, result.Output)
		})
	}
}

func assertNoTodoOutput(t *testing.T, output map[string]any) {
	t.Helper()
	for key, value := range output {
		text := strings.ToLower(strings.TrimSpace(fmt.Sprint(value)))
		if strings.Contains(text, "todo") || strings.Contains(text, "not yet implemented") {
			t.Fatalf("output[%s] contains placeholder text: %#v", key, value)
		}
	}
}
