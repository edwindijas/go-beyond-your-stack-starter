package catalogue

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Validates: Requirements 14.1, 14.2, 14.3
func TestReadmeHasComparisonSnippetsSections(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(deliveredRoot, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	headings := []string{
		"## comparison.json schema",
		"## snippets.json schema",
		"## Snippet authoring guidance",
		"## Weighting_Formula",
		"## Relationship ranges",
		"## Learning_Action rules",
		"## Language_Key table",
		"## Construct registry format",
	}
	for _, h := range headings {
		if !strings.Contains(text, h) {
			t.Errorf("README.md missing section heading %q", h)
		}
	}
}
