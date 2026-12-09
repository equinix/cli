package cmd

import (
	"net/http"
	"strings"
	"testing"
)

// Regression test: a --request value the SDK rejects, such as an operator
// that isn't in its enum, used to be dropped silently. The request then went
// out without a body, and the user saw "searchRequest is required" instead of
// the real problem.
func TestE2E_RequestInvalidValueIsReported(t *testing.T) {
	api := newFakeEquinixAPI(t)

	// rootCmd is shared across tests, so clear the flag this test sets.
	t.Cleanup(func() {
		c, _, err := rootCmd.Find([]string{"fabricv4", "connections", "search-connections"})
		if err != nil {
			return
		}
		if f := c.Flags().Lookup("request"); f != nil {
			_ = f.Value.Set("")
			f.Changed = false
		}
	})

	_, err := runCLI(t,
		"fabricv4", "connections", "search-connections",
		"--request", `{"searchRequest":{"filter":{"and":[{"property":"/name","operator":"NOT IN","values":["test"]}]}}}`,
	)
	if err == nil {
		t.Fatal("expected an error for an operator the SDK doesn't accept")
	}
	if !strings.Contains(err.Error(), "NOT IN") {
		t.Errorf("expected the error to name the rejected value, got: %v", err)
	}
	if strings.Contains(err.Error(), "is required and must be specified") {
		t.Errorf("expected the real problem, not a missing-body error, got: %v", err)
	}
	if api.seen(http.MethodPost, "/fabric/v4/connections/search") {
		t.Error("expected no request to be sent when --request is invalid")
	}
}
