package models

type Variable struct {
	Name    string `json:"name"`
	Type    string `json:"type"` // string|number|boolean|list
	Default any    `json:"default,omitempty"`
}