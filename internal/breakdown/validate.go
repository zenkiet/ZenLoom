package breakdown

import "fmt"

var (
	validSize       = set("S", "M", "L", "XL")
	validComplexity = set("S", "M", "L")
	validLevel      = set("junior", "middle", "senior")
	validType       = set(
		"ui-component", "service", "state", "form", "route-permission",
		"table-pagination", "model-typing", "api-integration", "test",
		"refactor", "docs",
	)
)

func (r Readiness) Validate() []string {
	var issues []string
	if !validSize[r.Size] {
		issues = append(issues, fmt.Sprintf("size %q not in S|M|L|XL", r.Size))
	}
	return issues
}

func (b Breakdown) Validate() []string {
	var issues []string
	if b.StorySummary == "" {
		issues = append(issues, "story_summary empty")
	}
	for i, t := range b.Tasks {
		if t.Title == "" {
			issues = append(issues, fmt.Sprintf("tasks[%d].title empty", i))
		}
		if !validType[t.Type] {
			issues = append(issues, fmt.Sprintf("tasks[%d].type %q invalid", i, t.Type))
		}
		if !validComplexity[t.Complexity] {
			issues = append(issues, fmt.Sprintf("tasks[%d].complexity %q invalid", i, t.Complexity))
		}
		if !validLevel[t.SuggestedLevel] {
			issues = append(issues, fmt.Sprintf("tasks[%d].suggested_level %q invalid", i, t.SuggestedLevel))
		}
	}
	return issues
}

func set(items ...string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, it := range items {
		m[it] = true
	}
	return m
}
