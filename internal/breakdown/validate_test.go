package breakdown

import "testing"

func TestReadinessValidate(t *testing.T) {
	tests := []struct {
		name string
		in   Readiness
		want int
	}{
		{"ok", Readiness{Ready: true, Size: "M"}, 0},
		{"bad size", Readiness{Size: "huge"}, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := len(tc.in.Validate()); got != tc.want {
				t.Fatalf("issues=%d want=%d", got, tc.want)
			}
		})
	}
}

func TestBreakdownValidate(t *testing.T) {
	good := Breakdown{
		StorySummary: "x",
		Tasks: []Task{{
			Title:          "t",
			Type:           "ui-component",
			Complexity:     "S",
			SuggestedLevel: "junior",
		}},
	}
	if issues := good.Validate(); len(issues) != 0 {
		t.Fatalf("expected clean, got %v", issues)
	}

	bad := Breakdown{
		Tasks: []Task{{Type: "nope", Complexity: "XXL", SuggestedLevel: "wizard"}},
	}
	if issues := bad.Validate(); len(issues) < 4 {
		t.Fatalf("expected >=4 issues, got %v", issues)
	}
}
