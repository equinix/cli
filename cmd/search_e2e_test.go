package cmd

import (
	"encoding/json"
	"net/http"
	"testing"
)

// Regression test: flags for fields nested inside a struct-typed body
// parameter, such as --search-request-filter-and and
// --search-request-pagination-limit, used to be dropped, so the SDK reported
// "searchRequest is required and must be specified".
func TestE2E_FabricSearchConnectionsNestedFlags(t *testing.T) {
	api := newFakeEquinixAPI(t)

	_, err := runCLI(t,
		"fabricv4", "connections", "search-connections",
		"--search-request-filter-and", `[{"property":"/name","operator":"=","values":["test"]}]`,
		"--search-request-pagination-limit", "5",
	)
	if err != nil {
		t.Fatalf("command failed: %v", err)
	}

	var sent struct {
		Filter struct {
			And []struct {
				Property string   `json:"property"`
				Operator string   `json:"operator"`
				Values   []string `json:"values"`
			} `json:"and"`
		} `json:"filter"`
		Pagination struct {
			Limit int `json:"limit"`
		} `json:"pagination"`
	}
	raw := api.body(http.MethodPost, "/fabric/v4/connections/search")
	if err := json.Unmarshal(raw, &sent); err != nil {
		t.Fatalf("could not decode the request body %q: %v", raw, err)
	}
	if len(sent.Filter.And) != 1 || sent.Filter.And[0].Property != "/name" {
		t.Errorf("expected the filter from --search-request-filter-and, got body %s", raw)
	}
	if sent.Pagination.Limit != 5 {
		t.Errorf("expected pagination limit 5 from --search-request-pagination-limit, got body %s", raw)
	}
}
