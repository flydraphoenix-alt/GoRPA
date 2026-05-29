package models

type OnErrorConfig struct {
	Action string `json:"action"` // stop|skip|goto
	Target string `json:"target,omitempty"`
}

type Step struct {
	ID            string            `json:"id"`
	Action        string            `json:"action"`
	Params        map[string]any    `json:"params"`
	Output        map[string]string `json:"output,omitempty"`

	Retry         int               `json:"retry,omitempty"`
	RetryInterval int               `json:"retry_interval,omitempty"`
	OnError       *OnErrorConfig    `json:"on_error,omitempty"`

	// Control flow
	If       string   `json:"if,omitempty"`
	Else     bool     `json:"else,omitempty"`
	Loop     any      `json:"loop,omitempty"`
	Break    bool     `json:"break,omitempty"`
	Continue bool     `json:"continue,omitempty"`
	Steps    []*Step  `json:"steps,omitempty"`
	ElseSteps []*Step `json:"else_steps,omitempty"`
}

func (s *Step) IsControlFlow() bool {
	return s.If != "" || s.Else || s.Loop != nil || s.Break || s.Continue
}