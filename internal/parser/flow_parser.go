package parser

import (
	"fmt"
	"os"

	"gorpa/internal/models"

	"gopkg.in/yaml.v3"
)

type FlowParser struct{}

func NewFlowParser() *FlowParser {
	return &FlowParser{}
}

func (p *FlowParser) ParseString(content string) (*models.FlowDefinition, error) {
	var raw map[string]any
	if err := yaml.Unmarshal([]byte(content), &raw); err != nil {
		return nil, fmt.Errorf("YAML parse error: %w", err)
	}
	return p.parseRoot(raw)
}

func (p *FlowParser) ParseFile(path string) (*models.FlowDefinition, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file error: %w", err)
	}
	flow, err := p.ParseString(string(content))
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}
	return flow, nil
}

func (p *FlowParser) parseRoot(raw map[string]any) (*models.FlowDefinition, error) {
	flow := &models.FlowDefinition{
		Name:        getString(raw, "name"),
		Description: getString(raw, "description"),
		Variables:   p.parseVariables(raw["variables"]),
	}
	var err error
	flow.Steps, err = p.parseSteps(raw["steps"])
	if err != nil {
		return nil, err
	}
	return flow, nil
}

func (p *FlowParser) parseVariables(raw any) map[string]*models.Variable {
	if raw == nil {
		return nil
	}
	m := raw.(map[string]any)
	vars := make(map[string]*models.Variable)
	for name, val := range m {
		vm := val.(map[string]any)
		vars[name] = &models.Variable{
			Name:    name,
			Type:    getString(vm, "type"),
			Default: vm["default"],
		}
	}
	return vars
}

func (p *FlowParser) parseSteps(raw any) ([]*models.Step, error) {
	if raw == nil {
		return nil, nil
	}
	arr := raw.([]any)
	steps := make([]*models.Step, 0, len(arr))
	for _, item := range arr {
		m := item.(map[string]any)
		step := &models.Step{
			ID:            getString(m, "id"),
			Action:        getString(m, "action"),
			Params:        getMap(m, "params"),
			Output:        getStringMap(m, "output"),
			Retry:         getInt(m, "retry"),
			RetryInterval: getInt(m, "retry_interval"),
			If:            getString(m, "if"),
			Loop:          m["loop"],
		}
		if m["else"] != nil {
			step.Else = true
		}
		if m["break"] != nil {
			step.Break = true
		}
		if m["continue"] != nil {
			step.Continue = true
		}
		if nested := m["steps"]; nested != nil {
			var err error
			step.Steps, err = p.parseSteps(nested)
			if err != nil {
				return nil, fmt.Errorf("steps in %s: %w", step.ID, err)
			}
		}
		if elseNested := m["else_steps"]; elseNested != nil {
			var err error
			step.ElseSteps, err = p.parseSteps(elseNested)
			if err != nil {
				return nil, fmt.Errorf("else_steps in %s: %w", step.ID, err)
			}
		}
		if oe := m["on_error"]; oe != nil {
			om := oe.(map[string]any)
			step.OnError = &models.OnErrorConfig{
				Action: getString(om, "action"),
				Target: getString(om, "target"),
			}
		}
		steps = append(steps, step)
	}
	return steps, nil
}

func (p *FlowParser) Validate(flow *models.FlowDefinition) []string {
	var errs []string
	ids := make(map[string]bool)
	for _, step := range flow.Steps {
		p.validateStep(step, ids, &errs)
	}
	return errs
}

func (p *FlowParser) validateStep(step *models.Step, ids map[string]bool, errs *[]string) {
	if step.ID != "" {
		if ids[step.ID] {
			*errs = append(*errs, fmt.Sprintf("duplicate step id: %s", step.ID))
		}
		ids[step.ID] = true
	}
	if !step.IsControlFlow() && step.Action == "" {
		*errs = append(*errs, fmt.Sprintf("step %s: missing action", step.ID))
	}
	for _, sub := range step.Steps {
		p.validateStep(sub, ids, errs)
	}
	for _, sub := range step.ElseSteps {
		p.validateStep(sub, ids, errs)
	}
}

func (p *FlowParser) ToYAML(flow *models.FlowDefinition) (string, error) {
	data, err := yaml.Marshal(flow)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ---- helpers ----

func getString(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getMap(m map[string]any, key string) map[string]any {
	if v, ok := m[key].(map[string]any); ok {
		return v
	}
	return make(map[string]any)
}

func getInt(m map[string]any, key string) int {
	switch v := m[key].(type) {
	case int:
		return v
	case float64:
		return int(v)
	}
	return 0
}

func getStringMap(m map[string]any, key string) map[string]string {
	if raw := m[key]; raw != nil {
		rm := raw.(map[string]any)
		result := make(map[string]string)
		for k, v := range rm {
			if s, ok := v.(string); ok {
				result[k] = s
			}
		}
		return result
	}
	return nil
}