package cmd

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/equinix/cli/internal/naming"
	"github.com/equinix/cli/internal/register"
	"github.com/equinix/cli/internal/smartviewv2"
	"github.com/spf13/cobra"
)

// TODO: Put service subcommands in separate packages to
// avoid variable naming collisions
var smartviewv2Debug bool

//go:embed descriptions/smartviewv2.json
var smartviewv2Descriptions []byte

// smartviewv2Cmd represents the smartviewv2 command. It is named after the
// canonical service name, with the versioned API name kept as an alias.
var smartviewv2Cmd = &cobra.Command{
	Use:     naming.CanonicalServiceName("smartviewv2"),
	Aliases: naming.ServiceAliases("smartviewv2"),
	Short:   "Manage Equinix smartviewv2 resources",
	Long: `Commands for managing Equinix smartviewv2 resources.

The smartviewv2 commands are dynamically generated based on the smartviewv2 API client,
providing access to all available API services.`,
	PersistentPreRun: func(cmd *cobra.Command, _ []string) {
		// Inject the client factory into the command context so that
		// it can be retrieved at execution time
		executionClientFactory := func() (register.APIClientInterface, error) {
			smartviewv2.SetDebug(smartviewv2Debug)
			return smartviewv2.NewClient()
		}
		cmd.SetContext(register.ContextWithClientFactory(cmd.Context(), executionClientFactory))
	},
}

func init() {
	registerService(smartviewv2Cmd, "smartviewv2")

	// Add common debug flag that will be inherited by all subcommands for smartviewv2
	smartviewv2Cmd.PersistentFlags().BoolVar(&smartviewv2Debug, "debug", false, "Enable debug logging for HTTP requests")

	// Add common format flag that will be inherited by all subcommands for smartviewv2
	smartviewv2Cmd.PersistentFlags().StringP("format", "f", "json", "Format to use for output (json or yaml)")

	// Load SDK descriptions for better command documentation
	if err := register.LoadDescriptions(smartviewv2Descriptions); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not load smartviewv2 descriptions: %v\n", err)
	}

	// Register commands at init time for help/discovery
	// We use a discovery client that doesn't require credentials for structure introspection
	// Actual API calls will validate credentials at runtime
	client, err := smartviewv2.NewClientForDiscovery()
	if err != nil {
		// If we can't even create a discovery client, log a warning but continue
		// Commands won't be available but the CLI won't crash
		fmt.Fprintf(os.Stderr, "Warning: Could not register smartviewv2 commands: %v\n", err)
		return
	}

	// Register all service commands dynamically
	err = register.ServiceCommands(smartviewv2Cmd, client, "smartviewv2")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to register smartviewv2 commands: %v\n", err)
	}

	// The versioned API name is already registered as an alias of the
	// canonical command name; add further aliases here as needed.
	//
	// Or add aliases to specific subcommands after registration:
	// if connectionsCmd, _, err := smartviewv2Cmd.Find([]string{"connections"}); err == nil {
	//     if createCmd, _, err := connectionsCmd.Find([]string{"create-connection"}); err == nil {
	//         createCmd.Aliases = []string{"create"}
	//     }
	// }
}
