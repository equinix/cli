package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

// serviceClaim records the service commands that share one canonical name.
type serviceClaim struct {
	// cmd is the only claimant, or the stub that replaced all claimants.
	cmd *cobra.Command
	// apiNames lists the versioned API name of each claimant.
	apiNames []string
}

// serviceRegistry adds service commands to a parent command. It detects two
// services that have the same canonical name, for example internetaccessv1
// and internetaccessv2. Both services then answer to their full API names
// only. The canonical name becomes a stub command that fails and lists the
// full API names.
type serviceRegistry struct {
	root   *cobra.Command
	claims map[string]*serviceClaim
	// stubs maps each ambiguous canonical name to its stub command.
	stubs map[string]*cobra.Command
}

func newServiceRegistry(root *cobra.Command) *serviceRegistry {
	return &serviceRegistry{
		root:   root,
		claims: map[string]*serviceClaim{},
		stubs:  map[string]*cobra.Command{},
	}
}

// serviceCommands is the registry for the root command.
var serviceCommands = newServiceRegistry(rootCmd)

// registerService adds a generated service command to the root command.
func registerService(svc *cobra.Command, apiName string) {
	serviceCommands.add(svc, apiName)
}

func (r *serviceRegistry) add(svc *cobra.Command, apiName string) {
	canonical := svc.Name()

	claim, taken := r.claims[canonical]
	if !taken {
		r.claims[canonical] = &serviceClaim{cmd: svc, apiNames: []string{apiName}}
		r.root.AddCommand(svc)
		return
	}

	if len(claim.apiNames) == 1 {
		// This is the first conflict. Move the earlier claimant to its full
		// API name and put a stub on the canonical name.
		r.root.RemoveCommand(claim.cmd)
		useAPIName(claim.cmd, claim.apiNames[0])
		r.root.AddCommand(claim.cmd)

		stub := newAmbiguousServiceCommand(canonical, claim)
		r.stubs[canonical] = stub
		claim.cmd = stub
		r.root.AddCommand(stub)
	}

	claim.apiNames = append(claim.apiNames, apiName)
	useAPIName(svc, apiName)
	r.root.AddCommand(svc)
	claim.cmd.Short = ambiguousServiceSummary(claim.apiNames)
}

// useAPIName makes the full API name the only name of a service command.
func useAPIName(svc *cobra.Command, apiName string) {
	svc.Use = apiName
	svc.Aliases = nil
}

func newAmbiguousServiceCommand(canonical string, claim *serviceClaim) *cobra.Command {
	return &cobra.Command{
		Use:                canonical,
		DisableFlagParsing: true,
		SilenceUsage:       true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return ambiguousServiceError(canonical, claim.apiNames)
		},
	}
}

func ambiguousServiceSummary(apiNames []string) string {
	return "Ambiguous service name. Use a full API name: " + strings.Join(sortedNames(apiNames), ", ")
}

func ambiguousServiceError(canonical string, apiNames []string) error {
	names := sortedNames(apiNames)
	return fmt.Errorf("the service name %q is ambiguous because more than one API version uses it.\n"+
		"Use one of these full API names:\n  %s",
		canonical, strings.Join(names, "\n  "))
}

func sortedNames(names []string) []string {
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	return sorted
}
