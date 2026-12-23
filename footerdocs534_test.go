package orion_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// The owner-facing surfaces exclude routing and operational metadata.
func TestFooterDocs534CanonicalWording(t *testing.T) {
	const canonical = "tokens + cache hit only"
	read := func(rel string) string {
		return strings.ToLower(docsTruthNorm(docsTruthDoc(t, rel)))
	}
	for _, rel := range []string{
		filepath.Join("docs", "quick-start.md"),
		filepath.Join("docs", "configuration.md"),
		filepath.Join("internal", "messaging", "commands.go"),
	} {
		if got := read(rel); !strings.Contains(got, canonical) {
			t.Errorf("%s does not state canonical footer wording %q", rel, canonical)
		}
	}
	for _, rel := range []string{
		"docs/quick-start.md", "docs/configuration.md", "docs/cost-and-sessions.md",
		"internal/messaging/commands.go", "internal/config/config.go", "internal/core/events.go",
		"internal/app/app.go", "internal/app/chats.go", "docs_truth_test.go",
	} {
		got := strings.ReplaceAll(read(rel), "// ", "")
		for _, stale := range []string{"routed model on custom aggregator turns", "footer names the model on custom", "(prompt <n>, <m> cached)"} {
			if strings.Contains(got, stale) {
				t.Errorf("%s contains obsolete routing detail %q", rel, stale)
			}
		}
	}
}
