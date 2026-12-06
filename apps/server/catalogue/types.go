// Package catalogue loads and validates the programming concepts catalogue.
package catalogue

// Concept mirrors concept.json.
type Concept struct {
	ID                 string   `json:"id"`
	Name               string   `json:"name"`
	Slug               string   `json:"slug"`
	Description        string   `json:"description"`
	Level              string   `json:"level"`
	Category           string   `json:"category"`
	ParentID           *string  `json:"parent_id"`
	Prerequisites      []string `json:"prerequisites"`
	LearningObjectives []string `json:"learning_objectives"`
	SubConcepts        []string `json:"sub_concepts"`
	RelatedConcepts    []string `json:"related_concepts"`
	Tags               []string `json:"tags"`
}

// Entry is a loaded file: its path (relative to the root, slash-separated)
// and parsed content.
type Entry struct {
	Path    string
	Concept Concept
}

// Issue is one validation error.
type Issue struct {
	Path    string // file path; empty for catalogue-wide issues
	Message string
}

// Summary holds catalogue counts.
type Summary struct {
	Total, Basic, Intermediate, Advanced int
	WithSubConcepts                      int // "parent concepts"
	WithPrerequisites                    int
	Errors                               int
}
