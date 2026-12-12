package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// resetFlags clears flags a test set, because all tests share rootCmd.
func resetFlags(t *testing.T, path []string, names ...string) {
	t.Cleanup(func() {
		c, _, err := rootCmd.Find(path)
		if err != nil {
			return
		}
		for _, name := range names {
			if f := c.Flags().Lookup(name); f != nil {
				_ = f.Value.Set("")
				f.Changed = false
			}
		}
	})
}

// Regression test: an invalid value in a JSON-typed flag used to be dropped,
// so a search with a mistyped filter ran unfiltered.
func TestE2E_InvalidJSONFlagIsReported(t *testing.T) {
	api := newFakeEquinixAPI(t)
	path := []string{"fabricv4", "connections", "search-connections"}
	resetFlags(t, path, "search-request-filter-and")

	_, err := runCLI(t, append(path,
		"--search-request-filter-and", `[{"property":"/name","operator":"=","values":"test"}]`,
	)...)
	if err == nil {
		t.Fatal("expected an error for a filter whose values aren't an array")
	}
	if !strings.Contains(err.Error(), "--search-request-filter-and") {
		t.Errorf("expected the error to name the flag, got: %v", err)
	}
	if api.seen(http.MethodPost, "/fabric/v4/connections/search") {
		t.Error("expected no request to be sent when a flag is invalid")
	}
}

// Regression test: slice-typed setter flags such as
// --connection-change-operation were never parsed, so the SDK reported
// "connectionChangeOperation is required and must be specified".
func TestE2E_SliceFlagIsSent(t *testing.T) {
	api := newFakeEquinixAPI(t)
	path := []string{"fabricv4", "connections", "update-connection-by-uuid"}
	resetFlags(t, path, "connection-id", "connection-change-operation")

	// The fake API has no PATCH handler, so the command fails after sending.
	_, err := runCLI(t, append(path,
		"--connection-id", "11111111-2222-3333-4444-555555555555",
		"--connection-change-operation", `[{"op":"replace","path":"/name","value":"renamed"}]`,
	)...)
	if err != nil && strings.Contains(err.Error(), "is required and must be specified") {
		t.Fatalf("expected --connection-change-operation to be sent, got: %v", err)
	}

	var sent []struct {
		Op    string `json:"op"`
		Path  string `json:"path"`
		Value string `json:"value"`
	}
	raw := api.body(http.MethodPatch, "/fabric/v4/connections/11111111-2222-3333-4444-555555555555")
	if err := json.Unmarshal(raw, &sent); err != nil {
		t.Fatalf("could not decode the request body %q: %v", raw, err)
	}
	if len(sent) != 1 || sent[0].Path != "/name" || sent[0].Value != "renamed" {
		t.Errorf("expected the operation from --connection-change-operation, got body %s", raw)
	}
}
