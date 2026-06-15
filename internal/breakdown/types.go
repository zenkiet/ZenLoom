package breakdown

type Readiness struct {
	Ready          bool     `json:"ready"`
	Size           string   `json:"size"`
	Missing        []string `json:"missing"`
	Clarifications []string `json:"clarifications"`
}

type Task struct {
	Title              string   `json:"title"`
	Type               string   `json:"type"`
	Complexity         string   `json:"complexity"`
	AcceptanceCriteria []string `json:"acceptance_criteria"`
	TestRequirements   []string `json:"test_requirements"`
	Dependencies       []string `json:"dependencies"`
	SuggestedLevel     string   `json:"suggested_level"`
}

type Breakdown struct {
	StorySummary string   `json:"story_summary"`
	Tasks        []Task   `json:"tasks"`
	Risks        []string `json:"risks"`
}
