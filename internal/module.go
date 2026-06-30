package internal

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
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

// iacStateModule provides a run-local in-memory IaC orchestration state store.
type iacStateModule struct {
	name   string
	config map[string]any
	mu     sync.RWMutex
	state  map[string]map[string]any
}

func newIaCStateModule(name string, config map[string]any) *iacStateModule {
	return &iacStateModule{name: name, config: config, state: make(map[string]map[string]any)}
}

func (m *iacStateModule) Init() error { return nil }

func (m *iacStateModule) Start(_ context.Context) error { return nil }

func (m *iacStateModule) Stop(_ context.Context) error { return nil }

func (m *iacStateModule) InvokeMethod(method string, args map[string]any) (map[string]any, error) {
	switch method {
	case "describe":
		return map[string]any{
			"name":            m.name,
			"module_type":     "iac.state",
			"mode":            "run-local in-memory state",
			"external_effect": "none",
			"config":          redactValue(m.config),
		}, nil
	case "validate":
		issues, warnings := validateIntentModule(m.name, "iac.state", m.config)
		warnings = append(warnings, "iac.state is run-local and in-memory; use provider plugins for persistent state backends")
		return map[string]any{"valid": len(issues) == 0, "issues": issues, "warnings": warnings, "external_effect": "none"}, nil
	case "get_state":
		key, err := requiredStringArg(args, "key")
		if err != nil {
			return nil, err
		}
		value, found := m.GetState(key)
		return map[string]any{"key": key, "found": found, "value": value}, nil
	case "set_state":
		key, err := requiredStringArg(args, "key")
		if err != nil {
			return nil, err
		}
		value, ok := args["value"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("set_state requires value object")
		}
		m.SetState(key, value)
		return map[string]any{"key": key, "stored": true}, nil
	case "delete_state":
		key, err := requiredStringArg(args, "key")
		if err != nil {
			return nil, err
		}
		m.mu.Lock()
		_, found := m.state[key]
		delete(m.state, key)
		m.mu.Unlock()
		return map[string]any{"key": key, "deleted": found}, nil
	case "list_state":
		m.mu.RLock()
		keys := make([]string, 0, len(m.state))
		for key := range m.state {
			keys = append(keys, key)
		}
		m.mu.RUnlock()
		sort.Strings(keys)
		return map[string]any{"keys": keys}, nil
	default:
		return nil, fmt.Errorf("iac.state module: unknown method %q", method)
	}
}

// GetState returns the current state for a resource key.
func (m *iacStateModule) GetState(key string) (map[string]any, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.state[key]
	if !ok {
		return nil, false
	}
	return cloneMap(v), true
}

// SetState stores the state for a resource key.
func (m *iacStateModule) SetState(key string, value map[string]any) {
	m.mu.Lock()
	m.state[key] = cloneMap(value)
	m.mu.Unlock()
}

func validateIntentModule(name, moduleType string, _ map[string]any) ([]string, []string) {
	issues := []string{}
	warnings := []string{}
	if strings.TrimSpace(name) == "" {
		issues = append(issues, "module name is required")
	}
	if strings.TrimSpace(moduleType) == "" {
		issues = append(issues, "module type is required")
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

func requiredStringArg(args map[string]any, key string) (string, error) {
	value, _ := args[key].(string)
	if strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("%s is required", key)
	}
	return value, nil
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
		return value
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

func cloneMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}
