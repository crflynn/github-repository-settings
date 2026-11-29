package settings

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Label declares one repository label. Omitted labels are unchanged.
type Label struct {
	Name        string  `json:"-" yaml:"name"`
	Color       string  `json:"-" yaml:"color,omitempty"`
	Description *string `json:"-" yaml:"description,omitempty"`
	State       string  `json:"-" yaml:"state,omitempty"`
}

// ValidateLabels checks repository label declarations before any API request.
func ValidateLabels(labels []Label) error {
	seen := make(map[string]struct{}, len(labels))
	for i, label := range labels {
		if strings.TrimSpace(label.Name) == "" {
			return fmt.Errorf("labels[%d].name is required", i)
		}
		key := strings.ToLower(label.Name)
		if _, exists := seen[key]; exists {
			return fmt.Errorf("labels contains duplicate name %q", label.Name)
		}
		seen[key] = struct{}{}

		state := label.State
		if state == "" {
			state = "present"
		}
		switch state {
		case "present":
			if len(label.Color) != 6 || strings.IndexFunc(label.Color, func(r rune) bool {
				return !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F'))
			}) >= 0 {
				return fmt.Errorf("labels[%d].color must be a six-digit hexadecimal value without #", i)
			}
			if label.Description != nil && utf8.RuneCountInString(*label.Description) > 100 {
				return fmt.Errorf("labels[%d].description must be at most 100 characters", i)
			}
		case "absent":
			if label.Color != "" || label.Description != nil {
				return fmt.Errorf("labels[%d] cannot include color or description when state is absent", i)
			}
		default:
			return fmt.Errorf("labels[%d].state must be present or absent", i)
		}
	}
	return nil
}
