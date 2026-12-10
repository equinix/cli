package cmd

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/equinix/cli/internal/internetaccessv2"
	"github.com/equinix/cli/internal/naming"
	"github.com/equinix/cli/internal/register"
	"github.com/spf13/cobra"
)

// TODO: Put service subcommands in separate packages to
// avoid variable naming collisions
var internetaccessv2Debug bool

//go:embed descriptions/internetaccessv2.json
var internetaccessv2Descriptions []byte

// internetaccessv2Cmd represents the internetaccessv2 command. It is named after the
// canonical service name, with the versioned API name kept as an alias.
var internetaccessv2Cmd = &cobra.Command{
	Use:     naming.CanonicalServiceName("internetaccessv2"),
	Aliases: naming.ServiceAliases("internetaccessv2"),
	Short:   "Manage Equinix internetaccessv2 resources",
	Long: `Commands for managing Equinix internetaccessv2 resources.

The internetaccessv2 commands are dynamically generated based on the internetaccessv2 API client,
providing access to all available API services.`,
	PersistentPreRun: func(cmd *cobra.Command, _ []string) {
		// Inject the client factory into the command context so that
		// it can be retrieved at execution time
		executionClientFactory := func() (register.APIClientInterface, error) {
			internetaccessv2.SetDebug(internetaccessv2Debug)
			return internetaccessv2.NewClient()
		}
		cmd.SetContext(register.ContextWithClientFactory(cmd.Context(), executionClientFactory))
	},
}

func init() {
	registerService(internetaccessv2Cmd, "internetaccessv2")

	// Add common debug flag that will be inherited by all subcommands for internetaccessv2
	internetaccessv2Cmd.PersistentFlags().BoolVar(&internetaccessv2Debug, "debug", false, "Enable debug logging for HTTP requests")

	// Add common format flag that will be inherited by all subcommands for internetaccessv2
	internetaccessv2Cmd.PersistentFlags().StringP("format", "f", "json", "Format to use for output (json or yaml)")

	// Load SDK descriptions for better command documentation
	if err := register.LoadDescriptions(internetaccessv2Descriptions); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not load internetaccessv2 descriptions: %v\n", err)
	}

	// Register commands at init time for help/discovery
	// We use a discovery client that doesn't require credentials for structure introspection
	// Actual API calls will validate credentials at runtime
	client, err := internetaccessv2.NewClientForDiscovery()
	if err != nil {
		// If we can't even create a discovery client, log a warning but continue
		// Commands won't be available but the CLI won't crash
		fmt.Fprintf(os.Stderr, "Warning: Could not register internetaccessv2 commands: %v\n", err)
		return
	}

	// Register all service commands dynamically
	err = register.ServiceCommands(internetaccessv2Cmd, client, "internetaccessv2")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to register internetaccessv2 commands: %v\n", err)
	}

	// The versioned API name is already registered as an alias of the
	// canonical command name; add further aliases here as needed.
	//
	// Or add aliases to specific subcommands after registration:
	// if connectionsCmd, _, err := internetaccessv2Cmd.Find([]string{"connections"}); err == nil {
	//     if createCmd, _, err := connectionsCmd.Find([]string{"create-connection"}); err == nil {
	//         createCmd.Aliases = []string{"create"}
	//     }
	// }
}
