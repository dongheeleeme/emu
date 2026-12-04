package prompt

import (
	"strings"
	"testing"
)

// Under `go test` stdin/stdout are not terminals, so every prompt must fail
// with an actionable message instead of a raw "EOF".
func TestPromptsFailCleanlyWithoutTTY(t *testing.T) {
	if IsInteractive() {
		t.Skip("running in a real terminal")
	}
	check := func(name string, err error) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), "not running in a terminal") {
			t.Errorf("%s: expected terminal error, got %v", name, err)
		}
	}
	_, err := PromptConfirm("sure?")
	check("confirm", err)
	_, err = PromptMultiSelect("pick", 3)
	check("multi", err)
	_, err = PromptSelectOne("pick", 3)
	check("one", err)
	_, err = PromptInput("name", "")
	check("input", err)
	_, err = PromptSelectFiltered("app", []string{"a"}, 5)
	check("filtered", err)
}
