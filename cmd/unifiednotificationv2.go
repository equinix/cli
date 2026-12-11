package cmd

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/equinix/cli/internal/naming"
	"github.com/equinix/cli/internal/register"
	"github.com/equinix/cli/internal/unifiednotificationv2"
	"github.com/spf13/cobra"
)

// TODO: Put service subcommands in separate packages to
// avoid variable naming collisions
var unifiednotificationv2Debug bool

//go:embed descriptions/unifiednotificationv2.json
var unifiednotificationv2Descriptions []byte

// unifiednotificationv2Cmd represents the unifiednotificationv2 command. It is named after the
// canonical service name, with the versioned API name kept as an alias.
var unifiednotificationv2Cmd = &cobra.Command{
	Use:     naming.CanonicalServiceName("unifiednotificationv2"),
	Aliases: naming.ServiceAliases("unifiednotificationv2"),
	Short:   "Manage Equinix unifiednotificationv2 resources",
	Long: `Commands for managing Equinix unifiednotificationv2 resources.

The unifiednotificationv2 commands are dynamically generated based on the unifiednotificationv2 API client,
providing access to all available API services.`,
	PersistentPreRun: func(cmd *cobra.Command, _ []string) {
		// Inject the client factory into the command context so that
		// it can be retrieved at execution time
		executionClientFactory := func() (register.APIClientInterface, error) {
			unifiednotificationv2.SetDebug(unifiednotificationv2Debug)
			return unifiednotificationv2.NewClient()
		}
		cmd.SetContext(register.ContextWithClientFactory(cmd.Context(), executionClientFactory))
	},
}

func init() {
	registerService(unifiednotificationv2Cmd, "unifiednotificationv2")

	// Add common debug flag that will be inherited by all subcommands for unifiednotificationv2
	unifiednotificationv2Cmd.PersistentFlags().BoolVar(&unifiednotificationv2Debug, "debug", false, "Enable debug logging for HTTP requests")

	// Add common format flag that will be inherited by all subcommands for unifiednotificationv2
	unifiednotificationv2Cmd.PersistentFlags().StringP("format", "f", "json", "Format to use for output (json or yaml)")

	// Load SDK descriptions for better command documentation
	if err := register.LoadDescriptions(unifiednotificationv2Descriptions); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not load unifiednotificationv2 descriptions: %v\n", err)
	}

	// Register commands at init time for help/discovery
	// We use a discovery client that doesn't require credentials for structure introspection
	// Actual API calls will validate credentials at runtime
	client, err := unifiednotificationv2.NewClientForDiscovery()
	if err != nil {
		// If we can't even create a discovery client, log a warning but continue
		// Commands won't be available but the CLI won't crash
		fmt.Fprintf(os.Stderr, "Warning: Could not register unifiednotificationv2 commands: %v\n", err)
		return
	}

	// Register all service commands dynamically
	err = register.ServiceCommands(unifiednotificationv2Cmd, client, "unifiednotificationv2")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to register unifiednotificationv2 commands: %v\n", err)
	}

	// The versioned API name is already registered as an alias of the
	// canonical command name; add further aliases here as needed.
	//
	// Or add aliases to specific subcommands after registration:
	// if connectionsCmd, _, err := unifiednotificationv2Cmd.Find([]string{"connections"}); err == nil {
	//     if createCmd, _, err := connectionsCmd.Find([]string{"create-connection"}); err == nil {
	//         createCmd.Aliases = []string{"create"}
	//     }
	// }
}
