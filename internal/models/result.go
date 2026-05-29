package models

type StepResult struct {
	Success bool          `json:"success"`
	Output  map[string]any `json:"output,omitempty"`
	Error   string        `json:"error,omitempty"`
}

type FlowResult struct {
	Success   bool         `json:"success"`
	Variables map[string]any `json:"variables,omitempty"`
	Logs      []LogEntry   `json:"logs"`
	Error     string       `json:"error,omitempty"`
}

type LogEntry struct {
	StepID    string  `json:"step_id"`
	Action    string  `json:"action"`
	Detail    string  `json:"detail,omitempty"`
	Status    string  `json:"status"` // running|success|failed|skipped|paused
	Timestamp float64 `json:"timestamp"`
}

type FlowStatus struct {
	Running   bool   `json:"running"`
	Paused    bool   `json:"paused"`
	CurrentID string `json:"current_step_id,omitempty"`
	Message   string `json:"message,omitempty"`
}