package internal

import (
	"reflect"
	"sync"
	"testing"
)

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

func TestIaCStateDeepCopiesTypedNestedState(t *testing.T) {
	module := newIaCStateModule("state", nil)
	typedNested := map[string]string{"image": "nginx"}
	if _, err := module.InvokeMethod("set_state", map[string]any{"key": "app", "value": map[string]any{"typed": typedNested}}); err != nil {
		t.Fatalf("set_state returned error: %v", err)
	}
	typedNested["image"] = "mutated"
	got, err := module.InvokeMethod("get_state", map[string]any{"key": "app"})
	if err != nil {
		t.Fatalf("get_state returned error: %v", err)
	}
	storedTyped := got["value"].(map[string]any)["typed"].(map[string]any)
	if storedTyped["image"] != "nginx" {
		t.Fatalf("typed nested state was mutated: %#v", storedTyped)
	}
}

func TestIaCStateDeepCopiesNestedState(t *testing.T) {
	module := newIaCStateModule("state", nil)
	original := map[string]any{"nested": map[string]any{"image": "nginx"}}
	if _, err := module.InvokeMethod("set_state", map[string]any{"key": "app", "value": original}); err != nil {
		t.Fatalf("set_state returned error: %v", err)
	}
	original["nested"].(map[string]any)["image"] = "mutated"

	got, err := module.InvokeMethod("get_state", map[string]any{"key": "app"})
	if err != nil {
		t.Fatalf("get_state returned error: %v", err)
	}
	value := got["value"].(map[string]any)
	if value["nested"].(map[string]any)["image"] != "nginx" {
		t.Fatalf("stored nested state was mutated: %#v", value)
	}
	value["nested"].(map[string]any)["image"] = "returned-mutation"
	got, err = module.InvokeMethod("get_state", map[string]any{"key": "app"})
	if err != nil {
		t.Fatalf("get_state second read returned error: %v", err)
	}
	value = got["value"].(map[string]any)
	if value["nested"].(map[string]any)["image"] != "nginx" {
		t.Fatalf("returned nested state mutated store: %#v", value)
	}
}

func TestIaCStateInvokeMethodStoresListsAndDeletesState(t *testing.T) {
	module := newIaCStateModule("state", nil)

	if _, err := module.InvokeMethod("set_state", map[string]any{"key": "app", "value": map[string]any{"image": "nginx"}}); err != nil {
		t.Fatalf("set_state returned error: %v", err)
	}
	got, err := module.InvokeMethod("get_state", map[string]any{"key": "app"})
	if err != nil {
		t.Fatalf("get_state returned error: %v", err)
	}
	if !reflect.DeepEqual(got["value"], map[string]any{"image": "nginx"}) {
		t.Fatalf("get_state value = %#v", got["value"])
	}
	listed, err := module.InvokeMethod("list_state", nil)
	if err != nil {
		t.Fatalf("list_state returned error: %v", err)
	}
	if !reflect.DeepEqual(listed["keys"], []string{"app"}) {
		t.Fatalf("keys = %#v, want [app]", listed["keys"])
	}
	if _, err := module.InvokeMethod("delete_state", map[string]any{"key": "app"}); err != nil {
		t.Fatalf("delete_state returned error: %v", err)
	}
	got, err = module.InvokeMethod("get_state", map[string]any{"key": "app"})
	if err != nil {
		t.Fatalf("get_state after delete returned error: %v", err)
	}
	if got["found"] != false {
		t.Fatalf("found after delete = %#v, want false", got["found"])
	}
}

func TestIaCStateConcurrentSetState(t *testing.T) {
	module := newIaCStateModule("state", nil)
	var wg sync.WaitGroup
	for _, key := range []string{"a", "b", "c"} {
		wg.Add(1)
		go func(key string) {
			defer wg.Done()
			_, err := module.InvokeMethod("set_state", map[string]any{"key": key, "value": map[string]any{"key": key}})
			if err != nil {
				t.Errorf("set_state(%s): %v", key, err)
			}
		}(key)
	}
	wg.Wait()

	listed, err := module.InvokeMethod("list_state", nil)
	if err != nil {
		t.Fatalf("list_state returned error: %v", err)
	}
	if !reflect.DeepEqual(listed["keys"], []string{"a", "b", "c"}) {
		t.Fatalf("keys = %#v, want [a b c]", listed["keys"])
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
