package engine

import (
	"fmt"
	"regexp"
	"strings"
)

type VariableManager struct {
	scopes []map[string]any
}

func NewVariableManager() *VariableManager {
	return &VariableManager{
		scopes: []map[string]any{{}},
	}
}

func (vm *VariableManager) PushScope() {
	vm.scopes = append(vm.scopes, map[string]any{})
}

func (vm *VariableManager) PopScope() {
	if len(vm.scopes) > 1 {
		vm.scopes = vm.scopes[:len(vm.scopes)-1]
	}
}

func (vm *VariableManager) SetVariable(name string, value any) {
	if len(vm.scopes) == 0 {
		vm.scopes = []map[string]any{{}}
	}
	vm.scopes[len(vm.scopes)-1][name] = value
}

func (vm *VariableManager) GetVariable(name string) any {
	for i := len(vm.scopes) - 1; i >= 0; i-- {
		if val, ok := vm.scopes[i][name]; ok {
			return val
		}
	}
	return nil
}

func (vm *VariableManager) GetAll() map[string]any {
	result := make(map[string]any)
	for _, scope := range vm.scopes {
		for k, v := range scope {
			result[k] = v
		}
	}
	return result
}

func (vm *VariableManager) ResolveTemplate(template string) string {
	re := regexp.MustCompile(`\$\{([^}]+)\}`)
	return re.ReplaceAllStringFunc(template, func(match string) string {
		path := match[2 : len(match)-1]
		val := vm.resolvePath(path)
		if val == nil {
			return match
		}
		return fmt.Sprintf("%v", val)
	})
}

func (vm *VariableManager) resolvePath(path string) any {
	parts := strings.SplitN(path, ".", 2)
	name := parts[0]
	val := vm.GetVariable(name)
	if val == nil {
		return nil
	}
	if len(parts) == 1 {
		return val
	}
	if m, ok := val.(map[string]any); ok {
		return m[parts[1]]
	}
	return nil
}

func (vm *VariableManager) SetFromOutput(outputMap map[string]string, result map[string]any) {
	for resultKey, varName := range outputMap {
		if val, ok := result[resultKey]; ok {
			vm.SetVariable(varName, val)
		}
	}
}

func (vm *VariableManager) InitVariables(vars map[string]any) {
	for name, val := range vars {
		if vm.GetVariable(name) == nil {
			vm.SetVariable(name, val)
		}
	}
}