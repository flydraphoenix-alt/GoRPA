package engine

import (
	"fmt"

	"gorpa/internal/models"
	"gorpa/internal/parser"
)

type BrowserActionsFunc = ActionHandler

type FlowEngine struct {
	parser   *parser.FlowParser
	runner   *StepRunner
	handlers map[string]BrowserActionsFunc
	logHook  func(models.LogEntry)
}

func NewFlowEngine() *FlowEngine {
	fe := &FlowEngine{
		parser:   parser.NewFlowParser(),
		handlers: make(map[string]BrowserActionsFunc),
		runner:   NewStepRunner(),
	}
	return fe
}

func (fe *FlowEngine) RegisterHandler(action string, fn BrowserActionsFunc) {
	fe.handlers[action] = fn
}

func (fe *FlowEngine) SetLogHook(hook func(models.LogEntry)) {
	fe.logHook = hook
	fe.runner.LogHook = hook
}

func (fe *FlowEngine) RunFlow(path string) (*models.FlowResult, error) {
	flow, err := fe.parser.ParseFile(path)
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}
	return fe.RunFlowDef(flow)
}

func (fe *FlowEngine) RunFlowDef(flow *models.FlowDefinition) (*models.FlowResult, error) {
	fe.runner.ctx = RunContext{Running: true, Paused: false}

	for k, v := range fe.handlers {
		fe.runner.handlers[k] = v
	}

	if flow.Variables != nil {
		for name, v := range flow.Variables {
			if fe.runner.VM.GetVariable(name) == nil && v.Default != nil {
				fe.runner.VM.SetVariable(name, v.Default)
			}
		}
	}

	results := fe.runner.RunSteps(flow.Steps)

	success := true
	var firstErr string
	for _, r := range results {
		if !r.Success {
			success = false
			firstErr = r.Error
			break
		}
	}

	return &models.FlowResult{
		Success:   success,
		Variables: fe.runner.VM.GetAll(),
		Logs:      []models.LogEntry{},
		Error:     firstErr,
	}, nil
}

func (fe *FlowEngine) Pause()   { fe.runner.Pause() }
func (fe *FlowEngine) Resume()  { fe.runner.Resume() }
func (fe *FlowEngine) Stop()    { fe.runner.Stop() }

func (fe *FlowEngine) IsRunning() bool {
	return fe.runner.ctx.Running && !fe.runner.ctx.Paused
}

func (fe *FlowEngine) GetStatus() *models.FlowStatus {
	return &models.FlowStatus{
		Running: fe.runner.ctx.Running,
		Paused:  fe.runner.ctx.Paused,
		Message: "",
	}
}