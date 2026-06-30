package internal

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	sdk "github.com/GoCodeAlone/workflow/plugin/external/sdk"
)

var templateVarPattern = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_.-]+)\s*\}\}`)

// genericStep executes provider-neutral platform intent steps. It never mutates
// provider resources; mutation-shaped step names are compatibility aliases that
// return dry-run intent output with external_effect=none.
type genericStep struct {
	name     string
	stepType string
	config   map[string]any
}

func newGenericStep(name, stepType string, config map[string]any) *genericStep {
	return &genericStep{name: name, stepType: stepType, config: config}
}

func (s *genericStep) Execute(
	_ context.Context,
	_ map[string]any,
	_ map[string]map[string]any,
	_ map[string]any,
	_ map[string]any,
	config map[string]any,
) (*sdk.StepResult, error) {
	merged := mergeMaps(s.config, config)
	if s.stepType == "step.platform_template" {
		return &sdk.StepResult{Output: renderTemplateOutput(s.name, s.stepType, merged)}, nil
	}
	return &sdk.StepResult{Output: platformIntentOutput(s.name, s.stepType, merged)}, nil
}

func renderTemplateOutput(name, stepType string, config map[string]any) map[string]any {
	template := stringValue(config["template"])
	vars := mapStringValues(config["vars"])
	missing := []string{}
	seenMissing := map[string]struct{}{}
	rendered := templateVarPattern.ReplaceAllStringFunc(template, func(match string) string {
		parts := templateVarPattern.FindStringSubmatch(match)
		if len(parts) != 2 {
			return ""
		}
		key := parts[1]
		if value, ok := vars[key]; ok {
			return value
		}
		if _, ok := seenMissing[key]; !ok {
			missing = append(missing, key)
			seenMissing[key] = struct{}{}
		}
		return ""
	})
	sort.Strings(missing)
	return map[string]any{
		"status":          "rendered",
		"step_type":       stepType,
		"name":            name,
		"rendered":        rendered,
		"missing_vars":    missing,
		"external_effect": "none",
		"message":         "rendered platform template intent without provider mutation",
	}
}

func platformIntentOutput(name, stepType string, config map[string]any) map[string]any {
	operation := operationForStepType(stepType)
	status := statusForOperation(operation)
	out := map[string]any{
		"status":          status,
		"operation":       operation,
		"step_type":       stepType,
		"name":            name,
		"module":          stringValue(config["module"]),
		"resource":        targetForStep(config),
		"external_effect": "none",
		"message":         fmt.Sprintf("planned %s intent for %s without provider mutation", operation, stepType),
	}
	if plugin := providerPluginForStep(stepType); plugin != "" {
		out["provider_plugin"] = plugin
		out["message"] = fmt.Sprintf("%s is an intent-only compatibility alias; use %s for real provider mutation", stepType, plugin)
	}
	return out
}

func operationForStepType(stepType string) string {
	last := stepType
	if idx := strings.LastIndex(stepType, "_"); idx >= 0 && idx+1 < len(stepType) {
		last = stepType[idx+1:]
	}
	switch last {
	case "plan", "apply", "status", "destroy", "deploy", "rollback", "promote", "failover", "weight", "sync", "submit", "logs", "delete", "list", "scale":
		return last
	case "detect":
		return "drift_detect"
	default:
		if strings.HasSuffix(stepType, "iac_drift_detect") {
			return "drift_detect"
		}
		return "plan"
	}
}

func statusForOperation(operation string) string {
	switch operation {
	case "status", "logs", "list":
		return "observed"
	default:
		return "planned"
	}
}

func providerPluginForStep(stepType string) string {
	if strings.HasPrefix(stepType, "step.do_") {
		return "workflow-plugin-digitalocean"
	}
	return ""
}

func targetForStep(config map[string]any) string {
	for _, key := range []string{"resource", "app_id", "app", "service", "api_id", "workflow_template", "component"} {
		if value := stringValue(config[key]); value != "" {
			return value
		}
	}
	return ""
}

func mergeMaps(base, override map[string]any) map[string]any {
	out := cloneMap(base)
	if out == nil {
		out = map[string]any{}
	}
	for key, value := range override {
		if key == "vars" {
			out[key] = mergeVars(mapStringValues(out[key]), mapStringValues(value))
			continue
		}
		out[key] = value
	}
	return out
}

func mergeVars(base, override map[string]string) map[string]any {
	out := make(map[string]any, len(base)+len(override))
	for key, value := range base {
		out[key] = value
	}
	for key, value := range override {
		out[key] = value
	}
	return out
}

func mapStringValues(value any) map[string]string {
	out := map[string]string{}
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			out[key] = stringValue(item)
		}
	case map[string]string:
		for key, item := range v {
			out[key] = item
		}
	}
	return out
}

func stringValue(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case fmt.Stringer:
		return v.String()
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}
