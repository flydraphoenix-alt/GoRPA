package locator

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"gorpa/internal/models"
)

// SelectorBuilder generates and ranks locator strategies.
type SelectorBuilder struct{}

func NewSelectorBuilder() *SelectorBuilder { return &SelectorBuilder{} }

type SelectorCandidate struct {
	Locator  *models.Locator
	Score    int
	Strategy string
}

func (sb *SelectorBuilder) BuildCandidates(tag, id, className, name, text, placeholder string) []*SelectorCandidate {
	var candidates []*SelectorCandidate

	if id != "" && isValidCSSId(id) {
		candidates = append(candidates, &SelectorCandidate{
			Locator:  &models.Locator{Strategy: "id", Value: id},
			Score:    100,
			Strategy: "id",
		})
	}

	if name != "" {
		candidates = append(candidates, &SelectorCandidate{
			Locator:  &models.Locator{Strategy: "name", Value: name},
			Score:    90,
			Strategy: "name",
		})
	}

	if className != "" {
		classes := strings.Fields(className)
		if len(classes) > 0 {
			css := "." + strings.Join(classes[:1], ".")
			candidates = append(candidates, &SelectorCandidate{
				Locator:  &models.Locator{Strategy: "css", Value: css},
				Score:    80,
				Strategy: "css (class)",
			})
		}
	}

	if tag != "" && text != "" {
		displayText := strings.TrimSpace(text)
		if len(displayText) > 0 && len(displayText) < 60 {
			candidates = append(candidates, &SelectorCandidate{
				Locator:  &models.Locator{Strategy: "text", Value: displayText},
				Score:    70,
				Strategy: "text",
			})
		}
	}

	if placeholder != "" {
		candidates = append(candidates, &SelectorCandidate{
			Locator:  &models.Locator{Strategy: "aria-label", Value: placeholder},
			Score:    75,
			Strategy: "aria-label",
		})
	}

	// CSS with tag + id
	if tag != "" && id != "" {
		candidates = append(candidates, &SelectorCandidate{
			Locator:  &models.Locator{Strategy: "css", Value: tag + "#" + id},
			Score:    95,
			Strategy: "css (tag#id)",
		})
	}

	// CSS with tag + class
	if tag != "" && className != "" {
		classes := strings.Fields(className)
		css := tag + "." + strings.Join(classes, ".")
		candidates = append(candidates, &SelectorCandidate{
			Locator:  &models.Locator{Strategy: "css", Value: css},
			Score:    60,
			Strategy: "css (tag.class)",
		})
	}

	// Fallback to tag only
	if tag != "" {
		candidates = append(candidates, &SelectorCandidate{
			Locator:  &models.Locator{Strategy: "css", Value: tag},
			Score:    30,
			Strategy: "css (tag)",
		})
	}

	sort.Slice(candidates, func(i, j int) bool { return candidates[i].Score > candidates[j].Score })
	return candidates
}

func (sb *SelectorBuilder) Recommend(locator *models.Locator) string {
	return fmt.Sprintf("%s=%s", locator.Strategy, locator.Value)
}

func (sb *SelectorBuilder) BuildLocator(c *SelectorCandidate) *models.Locator {
	return c.Locator
}

var cssIdRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_\-\.]*$`)

func isValidCSSId(s string) bool {
	return cssIdRe.MatchString(s)
}

func (sb *SelectorBuilder) ExportJSON(loc []*models.Locator) ([]byte, error) {
	return json.MarshalIndent(loc, "", "  ")
}