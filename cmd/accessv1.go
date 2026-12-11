package cmd

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/equinix/cli/internal/accessv1"
	"github.com/equinix/cli/internal/naming"
	"github.com/equinix/cli/internal/register"
	"github.com/spf13/cobra"
)

// TODO: Put service subcommands in separate packages to
// avoid variable naming collisions
var accessv1Debug bool

//go:embed descriptions/accessv1.json
var accessv1Descriptions []byte

// accessv1Cmd represents the accessv1 command. It is named after the
// canonical service name, with the versioned API name kept as an alias.
var accessv1Cmd = &cobra.Command{
	Use:     naming.CanonicalServiceName("accessv1"),
	Aliases: naming.ServiceAliases("accessv1"),
	Short:   "Manage Equinix accessv1 resources",
	Long: `Commands for managing Equinix accessv1 resources.

The accessv1 commands are dynamically generated based on the accessv1 API client,
providing access to all available API services.`,
	PersistentPreRun: func(cmd *cobra.Command, _ []string) {
		// Inject the client factory into the command context so that
		// it can be retrieved at execution time
		executionClientFactory := func() (register.APIClientInterface, error) {
			accessv1.SetDebug(accessv1Debug)
			return accessv1.NewClient()
		}
		cmd.SetContext(register.ContextWithClientFactory(cmd.Context(), executionClientFactory))
	},
}

func init() {
	registerService(accessv1Cmd, "accessv1")

	// Add common debug flag that will be inherited by all subcommands for accessv1
	accessv1Cmd.PersistentFlags().BoolVar(&accessv1Debug, "debug", false, "Enable debug logging for HTTP requests")

	// Add common format flag that will be inherited by all subcommands for accessv1
	accessv1Cmd.PersistentFlags().StringP("format", "f", "json", "Format to use for output (json or yaml)")

	// Load SDK descriptions for better command documentation
	if err := register.LoadDescriptions(accessv1Descriptions); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not load accessv1 descriptions: %v\n", err)
	}

	// Register commands at init time for help/discovery
	// We use a discovery client that doesn't require credentials for structure introspection
	// Actual API calls will validate credentials at runtime
	client, err := accessv1.NewClientForDiscovery()
	if err != nil {
		// If we can't even create a discovery client, log a warning but continue
		// Commands won't be available but the CLI won't crash
		fmt.Fprintf(os.Stderr, "Warning: Could not register accessv1 commands: %v\n", err)
		return
	}

	// Register all service commands dynamically
	err = register.ServiceCommands(accessv1Cmd, client, "accessv1")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to register accessv1 commands: %v\n", err)
	}

	// The versioned API name is already registered as an alias of the
	// canonical command name; add further aliases here as needed.
	//
	// Or add aliases to specific subcommands after registration:
	// if connectionsCmd, _, err := accessv1Cmd.Find([]string{"connections"}); err == nil {
	//     if createCmd, _, err := connectionsCmd.Find([]string{"create-connection"}); err == nil {
	//         createCmd.Aliases = []string{"create"}
	//     }
	// }
}
