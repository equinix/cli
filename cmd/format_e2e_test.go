package cmd

import (
	"slices"
	"strings"
	"testing"

	"github.com/equinix/cli/internal/format"
	"github.com/spf13/cobra"
)

const testIPBlockUUID = "11111111-2222-3333-4444-555555555555"

// Generated commands share the --format check with equinix api: an unknown
// value used to send the request and print a blank line.
func TestE2E_ServiceCommandRejectsUnknownFormat(t *testing.T) {
	api := newFakeEquinixAPI(t)

	out, err := runCLI(t, "fabricv4", "ip-blocks", "get-ip-block", "--uuid", testIPBlockUUID, "--format", "xml")
	if err == nil {
		t.Fatalf("command succeeded with --format xml, output %q", out)
	}
	if want := `invalid argument "xml" for "-f, --format" flag: must be json or yaml`; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.requests) != 0 {
		t.Errorf("made requests %v, want none", api.requests)
	}
}

func TestE2E_ServiceCommandYAMLFormat(t *testing.T) {
	newFakeEquinixAPI(t)
	t.Cleanup(func() {
		if fabric, _, err := rootCmd.Find([]string{"fabricv4"}); err == nil {
			_ = fabric.PersistentFlags().Set("format", "json")
		}
	})

	out, err := runCLI(t, "fabricv4", "ip-blocks", "get-ip-block", "--uuid", testIPBlockUUID, "-f", "yaml")
	if err != nil {
		t.Fatalf("command failed: %v", err)
	}
	if !strings.Contains(out, "uuid: "+testIPBlockUUID) {
		t.Errorf("expected YAML output with the IP block uuid, got:\n%s", out)
	}
}

// Both kinds of command register --format through format.AddFlag, which
// internal/format tests. Running __complete through rootCmd would add cobra's
// completion commands to the shared root, so this calls the registered
// completion function.
func TestE2E_FormatFlagCompletion(t *testing.T) {
	for _, path := range [][]string{
		{"api"},
		{"fabricv4", "ip-blocks", "get-ip-block"},
	} {
		c, _, err := rootCmd.Find(path)
		if err != nil {
			t.Fatalf("%v: %v", path, err)
		}
		complete, ok := c.GetFlagCompletionFunc("format")
		if !ok {
			t.Fatalf("%v: no completion registered for --format", path)
		}
		got, directive := complete(c, nil, "")
		if !slices.Equal(got, format.Values) || directive != cobra.ShellCompDirectiveNoFileComp {
			t.Errorf("%v: completions = %v, %v; want %v, no file completion", path, got, directive, format.Values)
		}
	}
}
