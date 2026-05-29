package system

import (
	"fmt"
	"time"

	"gorpa/internal/engine"
)

type Actions struct{}

func New() *Actions { return &Actions{} }

func (a *Actions) Wait(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	ms := 1000
	if v, ok := params["milliseconds"].(float64); ok {
		ms = int(v)
	} else if v, ok := params["milliseconds"].(int); ok {
		ms = v
	}
	time.Sleep(time.Duration(ms) * time.Millisecond)
	return map[string]any{"waited_ms": ms}, nil
}

func (a *Actions) Log(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	msg := ""
	if v, ok := params["message"].(string); ok {
		msg = v
	}
	level := "info"
	if v, ok := params["level"].(string); ok {
		level = v
	}
	fmt.Printf("[%s] %s\n", level, msg)
	return map[string]any{"level": level, "message": msg}, nil
}

func (a *Actions) SetVariable(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	name, _ := params["name"].(string)
	value := params["value"]
	if resolved, ok := value.(string); ok {
		value = vm.ResolveTemplate(resolved)
	}
	vm.SetVariable(name, value)
	return map[string]any{"name": name, "value": value}, nil
}