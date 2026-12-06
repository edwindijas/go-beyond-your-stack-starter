package catalogue

import (
	"testing"

	"pgregory.net/rapid"
)

// TestPropValidCataloguesPass checks Property 1: for any generated valid
// catalogue, the Validator returns zero issues.
//
// **Validates: Requirements 1.2, 1.5, 2.1, 2.2, 2.5, 3.1, 3.6, 4.2, 4.3, 4.4, 4.5, 4.6, 4.10, 9.1, 11.1**
func TestPropValidCataloguesPass(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genValidCatalogue(12).Draw(t, "catalogue")

		// In-memory validation.
		if issues := ValidateEntries(entries); len(issues) != 0 {
			t.Fatalf("valid in-memory catalogue reported issues: %v", issues)
		}

		// On-disk round trip through Load and Validate.
		root, cleanup, err := genWriteTempCatalogue(entries)
		if err != nil {
			t.Fatalf("write catalogue: %v", err)
		}
		defer cleanup()

		loaded, loadIssues := Load(root)
		if len(loadIssues) != 0 {
			t.Fatalf("load issues: %v", loadIssues)
		}
		if issues := ValidateEntries(loaded); len(issues) != 0 {
			t.Fatalf("valid on-disk catalogue reported issues: %v", issues)
		}
	})
}
