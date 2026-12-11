package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/equinix/cli/internal/naming"
	"github.com/spf13/cobra"
)

// TestNoConflictingServiceNames fails the build when two service commands
// claim the same name. Canonical service names drop the API version suffix,
// so two versions of the same API (e.g. fabricv4 and a future fabricv5) would
// otherwise silently shadow one another.
func TestNoConflictingServiceNames(t *testing.T) {
	claimedBy := map[string]string{}

	for _, cmd := range rootCmd.Commands() {
		for _, name := range append([]string{cmd.Name()}, cmd.Aliases...) {
			if owner, taken := claimedBy[name]; taken {
				t.Errorf("command name %q is claimed by both %q and %q", name, owner, cmd.Name())
				continue
			}
			claimedBy[name] = cmd.Name()
		}
	}
}

// TestServiceCommandsAreCanonical checks that each onboarded service is
// reachable under its canonical name and still under its versioned API name.
func TestServiceCommandsAreCanonical(t *testing.T) {
	for apiName, canonical := range map[string]string{
		"accesstokenv1":   "accesstoken",
		"eiav2":           "eia",
		"fabricv4":        "fabric",
		"lookupv2":        "lookup",
		"orderhistoryv1":  "orderhistory",
		"ordersv2":        "orders",
		"securecabinetv1": "securecabinet",
		"smarthandsv1":    "smarthands",
		"stsv1alpha":      "sts-alpha",
	} {
		for _, name := range []string{canonical, apiName} {
			cmd, _, err := rootCmd.Find([]string{name})
			if err != nil {
				t.Errorf("looking up %q: %v", name, err)
				continue
			}
			if cmd.Name() != canonical {
				t.Errorf("%q resolved to command %q, want %q", name, cmd.Name(), canonical)
			}
		}
	}
}

// TestAmbiguousServiceName checks that a canonical name shared by two API
// versions fails with the list of full API names, and that each full API name
// still reaches its own service.
func TestAmbiguousServiceName(t *testing.T) {
	root := &cobra.Command{Use: "equinix"}
	registry := newServiceRegistry(root)

	for _, apiName := range []string{"widgetv1", "widgetv2", "gadgetv1"} {
		svc := &cobra.Command{
			Use:     naming.CanonicalServiceName(apiName),
			Aliases: naming.ServiceAliases(apiName),
		}
		registry.add(svc, apiName)
	}

	root.SetArgs([]string{"widget", "--any-flag"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	err := root.Execute()
	if err == nil {
		t.Fatal("running the ambiguous name succeeded, want an error")
	}
	for _, want := range []string{`"widget" is ambiguous`, "widgetv1", "widgetv2"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "gadget") {
		t.Errorf("error %q lists an unrelated service", err)
	}

	for name, wantUse := range map[string]string{"widgetv1": "widgetv1", "widgetv2": "widgetv2", "gadget": "gadget", "gadgetv1": "gadget"} {
		found, _, err := root.Find([]string{name})
		if err != nil || found.Name() != wantUse {
			t.Errorf("Find(%q) = %v, %v, want command %q", name, found, err, wantUse)
		}
	}
}
