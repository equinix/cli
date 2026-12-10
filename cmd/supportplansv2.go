package cmd

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/equinix/cli/internal/supportplansv2"
	"github.com/equinix/cli/internal/naming"
	"github.com/equinix/cli/internal/register"
	"github.com/spf13/cobra"
)

// TODO: Put service subcommands in separate packages to
// avoid variable naming collisions
var supportplansv2Debug bool

//go:embed descriptions/supportplansv2.json
var supportplansv2Descriptions []byte

// supportplansv2Cmd represents the supportplansv2 command. It is named after the
// canonical service name, with the versioned API name kept as an alias.
var supportplansv2Cmd = &cobra.Command{
	Use:     naming.CanonicalServiceName("supportplansv2"),
	Aliases: naming.ServiceAliases("supportplansv2"),
	Short:   "Manage Equinix supportplansv2 resources",
	Long: `Commands for managing Equinix supportplansv2 resources.

The supportplansv2 commands are dynamically generated based on the supportplansv2 API client,
providing access to all available API services.`,
	PersistentPreRun: func(cmd *cobra.Command, _ []string) {
		// Inject the client factory into the command context so that
		// it can be retrieved at execution time
		executionClientFactory := func() (register.APIClientInterface, error) {
			supportplansv2.SetDebug(supportplansv2Debug)
			return supportplansv2.NewClient()
		}
		cmd.SetContext(register.ContextWithClientFactory(cmd.Context(), executionClientFactory))
	},
}

func init() {
	registerService(supportplansv2Cmd, "supportplansv2")

	// Add common debug flag that will be inherited by all subcommands for supportplansv2
	supportplansv2Cmd.PersistentFlags().BoolVar(&supportplansv2Debug, "debug", false, "Enable debug logging for HTTP requests")

	// Add common format flag that will be inherited by all subcommands for supportplansv2
	supportplansv2Cmd.PersistentFlags().StringP("format", "f", "json", "Format to use for output (json or yaml)")

	// Load SDK descriptions for better command documentation
	if err := register.LoadDescriptions(supportplansv2Descriptions); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not load supportplansv2 descriptions: %v\n", err)
	}

	// Register commands at init time for help/discovery
	// We use a discovery client that doesn't require credentials for structure introspection
	// Actual API calls will validate credentials at runtime
	client, err := supportplansv2.NewClientForDiscovery()
	if err != nil {
		// If we can't even create a discovery client, log a warning but continue
		// Commands won't be available but the CLI won't crash
		fmt.Fprintf(os.Stderr, "Warning: Could not register supportplansv2 commands: %v\n", err)
		return
	}

	// Register all service commands dynamically
	err = register.ServiceCommands(supportplansv2Cmd, client, "supportplansv2")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to register supportplansv2 commands: %v\n", err)
	}

	// The versioned API name is already registered as an alias of the
	// canonical command name; add further aliases here as needed.
	//
	// Or add aliases to specific subcommands after registration:
	// if connectionsCmd, _, err := supportplansv2Cmd.Find([]string{"connections"}); err == nil {
	//     if createCmd, _, err := connectionsCmd.Find([]string{"create-connection"}); err == nil {
	//         createCmd.Aliases = []string{"create"}
	//     }
	// }
}
