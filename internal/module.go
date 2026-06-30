package internal

import (
	"context"
	"fmt"
	"reflect"
	"strings"
)

const redactedValue = "<redacted>"

// genericModule is a provider-neutral platform intent module. It describes and
// validates platform configuration but never mutates provider resources.
type genericModule struct {
	name       string
	moduleType string
	config     map[string]any
}

func newGenericModule(name, moduleType string, config map[string]any) *genericModule {
	return &genericModule{name: name, moduleType: moduleType, config: config}
}

func (m *genericModule) Init() error { return nil }

func (m *genericModule) Start(_ context.Context) error { return nil }

func (m *genericModule) Stop(_ context.Context) error { return nil }

func (m *genericModule) InvokeMethod(method string, _ map[string]any) (map[string]any, error) {
	switch method {
	case "describe":
		return map[string]any{
			"name":            m.name,
			"module_type":     m.moduleType,
			"mode":            "intent-only",
			"external_effect": "none",
			"config":          redactValue(m.config),
			"message":         intentMessage(m.moduleType),
		}, nil
	case "validate":
		issues, warnings := validateIntentModule(m.name, m.moduleType, m.config)
		return map[string]any{
			"valid":           len(issues) == 0,
			"issues":          issues,
			"warnings":        warnings,
			"external_effect": "none",
		}, nil
	default:
		return nil, fmt.Errorf("platform module %s: unknown method %q", m.moduleType, method)
	}
}

func validateIntentModule(name, moduleType string, config map[string]any) ([]string, []string) {
	issues := []string{}
	warnings := []string{}
	if strings.TrimSpace(name) == "" {
		issues = append(issues, "module name is required")
	}
	if strings.TrimSpace(moduleType) == "" {
		issues = append(issues, "module type is required")
	}
	switch moduleType {
	case "platform.autoscaling":
		min, hasMin, minIssue := capacityValue(config["min_capacity"], "min_capacity")
		max, hasMax, maxIssue := capacityValue(config["max_capacity"], "max_capacity")
		if minIssue != "" {
			issues = append(issues, minIssue)
		}
		if maxIssue != "" {
			issues = append(issues, maxIssue)
		}
		if hasMin && hasMax && min > max {
			issues = append(issues, "min_capacity must be less than or equal to max_capacity")
		}
	case "platform.region_router":
		regions, regionIssues := regionValues(config["regions"])
		issues = append(issues, regionIssues...)
		if len(regionIssues) == 0 && len(regions) == 0 {
			issues = append(issues, "regions must contain at least one region")
		}
	}
	if isProviderCompatibilityType(moduleType) {
		warnings = append(warnings, fmt.Sprintf("%s is an intent-only compatibility alias; use %s for real %s mutation", moduleType, providerPluginFor(moduleType), providerNameFor(moduleType)))
	}
	return issues, warnings
}

func intentMessage(moduleType string) string {
	if isProviderCompatibilityType(moduleType) {
		return fmt.Sprintf("%s describes platform intent only; real provider mutation belongs in %s", moduleType, providerPluginFor(moduleType))
	}
	return fmt.Sprintf("%s describes provider-neutral platform intent", moduleType)
}

func isProviderCompatibilityType(typeName string) bool {
	return strings.HasPrefix(typeName, "platform.do") || typeName == "platform.doks"
}

func providerPluginFor(typeName string) string {
	if strings.HasPrefix(typeName, "platform.do") || typeName == "platform.doks" {
		return "workflow-plugin-digitalocean"
	}
	return "the matching provider plugin"
}

func providerNameFor(typeName string) string {
	if strings.HasPrefix(typeName, "platform.do") || typeName == "platform.doks" {
		return "DigitalOcean"
	}
	return "provider"
}

func redactValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			if isSensitiveKey(key) {
				out[key] = redactedValue
				continue
			}
			out[key] = redactValue(item)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = redactValue(item)
		}
		return out
	case []string:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = item
		}
		return out
	default:
		return redactReflectValue(value)
	}
}

func isSensitiveKey(key string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(key, "-", "_"))
	patterns := []string{"token", "secret", "password", "credential", "api_key", "apikey", "authorization", "bearer", "client_secret", "refresh_token", "private_key"}
	for _, pattern := range patterns {
		if strings.Contains(normalized, pattern) {
			return true
		}
	}
	return false
}

func capacityValue(value any, field string) (int, bool, string) {
	switch v := value.(type) {
	case nil:
		return 0, false, ""
	case int:
		return v, true, ""
	case int32:
		return int(v), true, ""
	case int64:
		return int(v), true, ""
	case float64:
		if v != float64(int(v)) {
			return 0, false, field + " must be an integer"
		}
		return int(v), true, ""
	default:
		return 0, false, field + " must be an integer"
	}
}

func regionValues(value any) ([]string, []string) {
	switch v := value.(type) {
	case []string:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s := strings.TrimSpace(item); s != "" {
				out = append(out, s)
			}
		}
		return out, nil
	case []any:
		out := make([]string, 0, len(v))
		issues := []string{}
		for i, item := range v {
			s, ok := item.(string)
			if !ok {
				issues = append(issues, fmt.Sprintf("regions[%d] must be a string", i))
				continue
			}
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, s)
			}
		}
		return out, issues
	default:
		if value == nil {
			return nil, nil
		}
		return nil, []string{"regions must be a list of strings"}
	}
}

func redactReflectValue(value any) any {
	rv := reflect.ValueOf(value)
	if !rv.IsValid() {
		return value
	}
	switch rv.Kind() {
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return value
		}
		out := make(map[string]any, rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			key := iter.Key().String()
			if isSensitiveKey(key) {
				out[key] = redactedValue
				continue
			}
			out[key] = redactValue(iter.Value().Interface())
		}
		return out
	case reflect.Slice, reflect.Array:
		out := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			out[i] = redactValue(rv.Index(i).Interface())
		}
		return out
	default:
		return value
	}
}

func cloneMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	return deepCopyValue(in).(map[string]any)
}

func deepCopyValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			out[key] = deepCopyValue(item)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = deepCopyValue(item)
		}
		return out
	case []string:
		out := make([]string, len(v))
		copy(out, v)
		return out
	default:
		return deepCopyReflectValue(value)
	}
}

func deepCopyReflectValue(value any) any {
	rv := reflect.ValueOf(value)
	if !rv.IsValid() {
		return value
	}
	switch rv.Kind() {
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return value
		}
		out := make(map[string]any, rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			out[iter.Key().String()] = deepCopyValue(iter.Value().Interface())
		}
		return out
	case reflect.Slice, reflect.Array:
		out := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			out[i] = deepCopyValue(rv.Index(i).Interface())
		}
		return out
	default:
		return value
	}
}
