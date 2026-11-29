package settings

import (
	"strings"
	"testing"
)

func TestDecodeAcceptsRepositoryLabels(t *testing.T) {
	decoded, err := Decode([]byte(`labels:
  - name: bug
    color: b60205
    description: Something is not working
  - name: archived
    state: absent
`))
	if err != nil {
		t.Fatalf("Decode rejected valid label declarations: %v", err)
	}
	if len(decoded.Labels) != 2 || decoded.Labels[0].Name != "bug" || decoded.Labels[0].Color != "b60205" || decoded.Labels[1].State != "absent" {
		t.Fatalf("labels were not decoded: %#v", decoded.Labels)
	}
}

func TestValidateLabelsRejectsInvalidDeclarations(t *testing.T) {
	tests := []struct {
		name   string
		labels []Label
		want   string
	}{
		{
			name:   "missing name",
			labels: []Label{{Color: "b60205"}},
			want:   "name is required",
		},
		{
			name:   "invalid color",
			labels: []Label{{Name: "bug", Color: "#b60205"}},
			want:   "six-digit hexadecimal",
		},
		{
			name: "duplicate names ignoring case",
			labels: []Label{
				{Name: "Bug", Color: "b60205"},
				{Name: "bug", Color: "b60205"},
			},
			want: "duplicate name",
		},
		{
			name:   "absent label with values",
			labels: []Label{{Name: "old", State: "absent", Color: "b60205"}},
			want:   "cannot include color or description",
		},
		{
			name:   "unknown state",
			labels: []Label{{Name: "bug", Color: "b60205", State: "unknown"}},
			want:   "state must be present or absent",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateLabels(test.labels)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("ValidateLabels() error = %v, want substring %q", err, test.want)
			}
		})
	}
}

func TestValidateLabelsRejectsLongDescription(t *testing.T) {
	description := strings.Repeat("x", 101)
	err := ValidateLabels([]Label{{Name: "bug", Color: "b60205", Description: &description}})
	if err == nil || !strings.Contains(err.Error(), "description must be at most 100 characters") {
		t.Fatalf("ValidateLabels() error = %v, want description length error", err)
	}
}
