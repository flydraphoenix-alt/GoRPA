package models

type FlowDefinition struct {
	Name        string                  `json:"name"`
	Description string                  `json:"description,omitempty"`
	Variables   map[string]*Variable    `json:"variables,omitempty"`
	Steps       []*Step                 `json:"steps"`
}