package engine

import (
	"gorpa/internal/models"
)

type ErrorAction int

const (
	ActionRetry ErrorAction = iota
	ActionSkip
	ActionAbort
	ActionGoto
)

type ErrorHandler struct{}

func NewErrorHandler() *ErrorHandler {
	return &ErrorHandler{}
}

func (eh *ErrorHandler) HandleError(step *models.Step, errMsg string) ErrorAction {
	if step == nil || step.OnError == nil {
		return ActionAbort
	}
	switch step.OnError.Action {
	case "skip":
		return ActionSkip
	case "goto":
		return ActionGoto
	default:
		return ActionAbort
	}
}

func (eh *ErrorHandler) ShouldRetry(step *models.Step) bool {
	return step != nil && step.Retry > 0
}