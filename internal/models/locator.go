package models

type Locator struct {
	Strategy string `json:"strategy"` // css|xpath|text|role|id|name|data-testid|aria-label
	Value    string `json:"value"`
	Frame    string `json:"frame,omitempty"`
	Window   string `json:"window,omitempty"`
	Index    int    `json:"index,omitempty"`
	ZIndex   int    `json:"z_index,omitempty"`
}

// BuildString converts Locator to a Playwright-style locator string.
func (l *Locator) BuildString() string {
	switch l.Strategy {
	case "css":
		return l.Value
	case "xpath":
		return "xpath=" + l.Value
	case "text":
		return "text=" + l.Value
	case "role":
		return "role=" + l.Value
	case "id":
		return "#" + l.Value
	case "name":
		return "[name=" + l.Value + "]"
	case "data-testid":
		return "[data-testid=" + l.Value + "]"
	case "aria-label":
		return "[aria-label=" + l.Value + "]"
	default:
		return l.Value
	}
}