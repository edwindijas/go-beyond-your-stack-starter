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
	// Supported lists skill slugs the concept applies to; "*" means all.
	Supported []string `json:"supported"`
	// LearningOrder ranks the concept within its level and catalogue.
	LearningOrder int `json:"learning_order"`
}

// Entry is a loaded file: its path (relative to the root, slash-separated)
// and parsed content.
type Entry struct {
	Path    string
	Concept Concept
	// Catalogue is "programming" or a skill slug. The caller sets it; Load
	// does not know which root it reads.
	Catalogue string
}

// Severity classifies an Issue. The zero value is treated as an error.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Issue is one validation finding.
type Issue struct {
	Path     string // file path; empty for catalogue-wide issues
	Message  string
	Severity Severity // zero value ("") is treated as SeverityError
}

// IsError reports whether the issue counts as an error (anything but a warning).
func (i Issue) IsError() bool { return i.Severity != SeverityWarning }

// Summary holds catalogue counts.
type Summary struct {
	Total, Basic, Intermediate, Advanced int
	WithSubConcepts                      int // "parent concepts"
	WithPrerequisites                    int
	Errors                               int
}
