package engine

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"gorpa/internal/models"
)

type ActionHandler func(params map[string]any, vm *VariableManager) (map[string]any, error)

type RunContext struct {
	Running        bool
	Paused         bool
	LoopCount      int
	BreakCalled    bool
	ContinueCalled bool
	StopRequested  bool
}

type StepRunner struct {
	VM       *VariableManager
	EH       *ErrorHandler
	EE       *ExpressionEval
	LogHook  func(models.LogEntry)
	handlers map[string]ActionHandler
	ctx      RunContext
	mu       sync.RWMutex
}

func NewStepRunner() *StepRunner {
	return &StepRunner{
		VM:       NewVariableManager(),
		EH:       NewErrorHandler(),
		EE:       NewExpressionEval(),
		handlers: make(map[string]ActionHandler),
		ctx:      RunContext{Running: true},
	}
}

func (sr *StepRunner) RegisterHandler(action string, h ActionHandler) {
	sr.handlers[action] = h
}

func (sr *StepRunner) SetLogHook(hook func(models.LogEntry)) {
	sr.LogHook = hook
}

func (sr *StepRunner) log(stepID, action, detail, status string) {
	entry := models.LogEntry{
		StepID:    stepID,
		Action:    action,
		Detail:    detail,
		Status:    status,
		Timestamp: float64(time.Now().UnixMilli()),
	}
	if sr.LogHook != nil {
		sr.LogHook(entry)
	}
}

func (sr *StepRunner) resolveParams(params map[string]any) map[string]any {
	if params == nil {
		return nil
	}
	resolved := make(map[string]any)
	for k, v := range params {
		resolved[k] = sr.resolveValue(v)
	}
	return resolved
}

func (sr *StepRunner) resolveValue(v any) any {
	switch val := v.(type) {
	case string:
		return sr.VM.ResolveTemplate(val)
	case map[string]any:
		result := make(map[string]any)
		for k2, v2 := range val {
			result[k2] = sr.resolveValue(v2)
		}
		return result
	case []any:
		result := make([]any, len(val))
		for i, v2 := range val {
			result[i] = sr.resolveValue(v2)
		}
		return result
	default:
		return val
	}
}

func (sr *StepRunner) runStep(step *models.Step) *models.StepResult {
	if sr.ctx.StopRequested {
		return &models.StepResult{Success: false, Error: "stopped"}
	}
	for sr.ctx.Paused {
		sr.mu.Unlock()
		time.Sleep(100 * time.Millisecond)
		sr.mu.Lock()
		if sr.ctx.StopRequested {
			sr.mu.Unlock()
			return &models.StepResult{Success: false, Error: "stopped"}
		}
	}

	sr.log(step.ID, step.Action, "", "running")
	resolved := sr.resolveParams(step.Params)

	var result map[string]any
	var err error

	maxRetries := step.Retry
	if maxRetries == 0 {
		maxRetries = 1
	}

	for attempt := 0; attempt < maxRetries; attempt++ {
		result, err = sr.executeAction(step.Action, resolved)
		if err == nil {
			break
		}
		if attempt < maxRetries-1 {
			interval := step.RetryInterval
			if interval == 0 {
				interval = 1000
			}
			time.Sleep(time.Duration(interval) * time.Millisecond)
		}
	}

	if err != nil {
		sr.log(step.ID, step.Action, err.Error(), "failed")
		return &models.StepResult{Success: false, Error: err.Error()}
	}

	if step.Output != nil {
		sr.VM.SetFromOutput(step.Output, result)
	}

	sr.log(step.ID, step.Action, formatResult(result), "success")
	return &models.StepResult{Success: true, Output: result}
}

func (sr *StepRunner) executeAction(action string, params map[string]any) (map[string]any, error) {
	handler, ok := sr.handlers[action]
	if !ok {
		return nil, fmt.Errorf("unknown action: %s", action)
	}
	return handler(params, sr.VM)
}

func (sr *StepRunner) RunSteps(steps []*models.Step) []*models.StepResult {
	results := []*models.StepResult{}
	i := 0

	for i < len(steps) {
		sr.mu.RLock()
		if sr.ctx.StopRequested {
			sr.mu.RUnlock()
			break
		}
		for sr.ctx.Paused {
			sr.mu.RUnlock()
			time.Sleep(100 * time.Millisecond)
			sr.mu.RLock()
			if sr.ctx.StopRequested {
				sr.mu.RUnlock()
				break
			}
		}
		sr.mu.RUnlock()

		step := steps[i]
		i++

		if step.Break {
			sr.mu.Lock()
			sr.ctx.BreakCalled = true
			sr.mu.Unlock()
			break
		}
		if step.Continue {
			sr.mu.Lock()
			sr.ctx.ContinueCalled = true
			sr.mu.Unlock()
			break
		}

		if step.If != "" {
			sr.runIfBlock(step)
			continue
		}
		if step.Loop != nil {
			i = sr.runLoopBlock(step, i)
			continue
		}

		result := sr.runStep(step)
		results = append(results, result)

		if !result.Success {
			action := sr.EH.HandleError(step, result.Error)
			switch action {
			case ActionSkip:
				results = append(results, &models.StepResult{Success: true})
			case ActionAbort:
				return results
			case ActionGoto:
				target := step.OnError.Target
				next := sr.findStepIndex(steps, target, i)
				if next >= 0 {
					i = next
				}
			}
		}
	}

	return results
}

func (sr *StepRunner) runIfBlock(step *models.Step) {
	ok := sr.EE.SafeEval(step.If, sr.VM.GetAll())
	sr.VM.PushScope()
	defer sr.VM.PopScope()

	block := step.Steps
	if !ok && step.ElseSteps != nil {
		block = step.ElseSteps
	}
	if block != nil {
		sr.RunSteps(block)
	}
}

func (sr *StepRunner) runLoopBlock(step *models.Step, currentIdx int) int {
	count := sr.resolveLoopCount(step.Loop)
	sr.VM.PushScope()
	defer sr.VM.PopScope()

	for iter := 0; iter < count; iter++ {
		sr.mu.Lock()
		sr.ctx.LoopCount = iter
		sr.mu.Unlock()

		sr.RunSteps(step.Steps)

		sr.mu.RLock()
		if sr.ctx.BreakCalled {
			sr.ctx.BreakCalled = false
			sr.mu.RUnlock()
			break
		}
		sr.mu.RUnlock()
	}
	_ = currentIdx // may be used for goto
	return currentIdx
}

func (sr *StepRunner) resolveLoopCount(loop any) int {
	switch v := loop.(type) {
	case int:
		return v
	case float64:
		return int(v)
	case string:
		resolved := sr.VM.ResolveTemplate(v)
		if i, err := strconv.Atoi(resolved); err == nil {
			return i
		}
		if sr.EE.SafeEval(v, sr.VM.GetAll()) {
			return 1
		}
		return 0
	}
	return 0
}

func (sr *StepRunner) findStepIndex(steps []*models.Step, targetID string, from int) int {
	for i := from; i < len(steps); i++ {
		if steps[i].ID == targetID {
			return i
		}
	}
	return -1
}

func (sr *StepRunner) Stop() {
	sr.mu.Lock()
	sr.ctx.StopRequested = true
	sr.mu.Unlock()
}

func (sr *StepRunner) Pause() {
	sr.mu.Lock()
	sr.ctx.Paused = true
	sr.mu.Unlock()
}

func (sr *StepRunner) Resume() {
	sr.mu.Lock()
	sr.ctx.Paused = false
	sr.mu.Unlock()
}

func formatResult(r map[string]any) string {
	if r == nil || len(r) == 0 {
		return ""
	}
	if text, ok := r["text"].(string); ok && text != "" {
		return text
	}
	s := ""
	for k, v := range r {
		s += fmt.Sprintf("%s=%v ", k, v)
	}
	return s
}