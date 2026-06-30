package internal

import "testing"

func TestGenericModuleDescribeRedactsSecretsRecursively(t *testing.T) {
	module := newGenericModule("prod", "platform.do_app", map[string]any{
		"token": "dop_live_secret",
		"nested": map[string]any{
			"client_secret": "client-secret",
			"safe":          "visible",
		},
		"items": []any{
			map[string]any{"authorization": "Bearer abc", "name": "svc"},
		},
	})

	result, err := module.InvokeMethod("describe", nil)
	if err != nil {
		t.Fatalf("InvokeMethod describe returned error: %v", err)
	}

	if result["name"] != "prod" || result["module_type"] != "platform.do_app" {
		t.Fatalf("unexpected describe result: %#v", result)
	}
	config := result["config"].(map[string]any)
	if config["token"] != redactedValue {
		t.Fatalf("token was not redacted: %#v", config["token"])
	}
	nested := config["nested"].(map[string]any)
	if nested["client_secret"] != redactedValue {
		t.Fatalf("nested client_secret was not redacted: %#v", nested["client_secret"])
	}
	if nested["safe"] != "visible" {
		t.Fatalf("safe value changed: %#v", nested["safe"])
	}
	items := config["items"].([]any)
	item := items[0].(map[string]any)
	if item["authorization"] != redactedValue {
		t.Fatalf("authorization was not redacted: %#v", item["authorization"])
	}
}

func TestGenericModuleDescribeRedactsTypedStringMaps(t *testing.T) {
	module := newGenericModule("prod", "platform.provider", map[string]any{
		"settings": map[string]string{"api_key": "secret", "region": "sfo3"},
	})

	result, err := module.InvokeMethod("describe", nil)
	if err != nil {
		t.Fatalf("InvokeMethod describe returned error: %v", err)
	}
	config := result["config"].(map[string]any)
	settings := config["settings"].(map[string]any)
	if settings["api_key"] != redactedValue {
		t.Fatalf("typed map api_key was not redacted: %#v", settings["api_key"])
	}
	if settings["region"] != "sfo3" {
		t.Fatalf("safe typed map value changed: %#v", settings["region"])
	}
}

func TestGenericModuleValidateRejectsFractionalAutoscalingCapacity(t *testing.T) {
	module := newGenericModule("scale", "platform.autoscaling", map[string]any{"min_capacity": 1.9, "max_capacity": 2})

	result, err := module.InvokeMethod("validate", nil)
	if err != nil {
		t.Fatalf("InvokeMethod validate returned error: %v", err)
	}
	issues := result["issues"].([]string)
	if !containsStringValue(issues, "min_capacity must be an integer") {
		t.Fatalf("issues = %#v", issues)
	}
}

func TestGenericModuleValidateRejectsWrongRegionListType(t *testing.T) {
	module := newGenericModule("router", "platform.region_router", map[string]any{"regions": "sfo3"})

	result, err := module.InvokeMethod("validate", nil)
	if err != nil {
		t.Fatalf("InvokeMethod validate returned error: %v", err)
	}
	issues := result["issues"].([]string)
	if !containsStringValue(issues, "regions must be a list of strings") {
		t.Fatalf("issues = %#v", issues)
	}
}

func TestGenericModuleValidateRejectsNonStringRegions(t *testing.T) {
	module := newGenericModule("router", "platform.region_router", map[string]any{"regions": []any{"sfo3", 123}})

	result, err := module.InvokeMethod("validate", nil)
	if err != nil {
		t.Fatalf("InvokeMethod validate returned error: %v", err)
	}
	issues := result["issues"].([]string)
	if !containsStringValue(issues, "regions[1] must be a string") {
		t.Fatalf("issues = %#v", issues)
	}
}

func TestGenericModuleValidateRejectsInvalidAutoscalingRange(t *testing.T) {
	module := newGenericModule("scale", "platform.autoscaling", map[string]any{"min_capacity": 5, "max_capacity": 2})

	result, err := module.InvokeMethod("validate", nil)
	if err != nil {
		t.Fatalf("InvokeMethod validate returned error: %v", err)
	}
	if result["valid"] != false {
		t.Fatalf("valid = %#v, want false", result["valid"])
	}
	issues := result["issues"].([]string)
	if !containsStringValue(issues, "min_capacity must be less than or equal to max_capacity") {
		t.Fatalf("issues = %#v", issues)
	}
}

func TestGenericModuleValidateReportsIntentOnlyWarnings(t *testing.T) {
	module := newGenericModule("", "platform.do_app", map[string]any{})

	result, err := module.InvokeMethod("validate", nil)
	if err != nil {
		t.Fatalf("InvokeMethod validate returned error: %v", err)
	}

	if result["valid"] != false {
		t.Fatalf("valid = %#v, want false", result["valid"])
	}
	issues := result["issues"].([]string)
	wantIssue := "module name is required"
	if !containsStringValue(issues, wantIssue) {
		t.Fatalf("issues = %#v, want %q", issues, wantIssue)
	}
	warnings := result["warnings"].([]string)
	wantWarning := "platform.do_app is an intent-only compatibility alias; use workflow-plugin-digitalocean for real DigitalOcean mutation"
	if !containsStringValue(warnings, wantWarning) {
		t.Fatalf("warnings = %#v, want %q", warnings, wantWarning)
	}
}

func TestGenericModuleUnknownMethodReturnsError(t *testing.T) {
	module := newGenericModule("prod", "platform.context", nil)
	if _, err := module.InvokeMethod("mutate", nil); err == nil {
		t.Fatal("InvokeMethod unknown method returned nil error")
	}
}

func containsStringValue(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
