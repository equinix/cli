package cmd

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/equinix/cli/internal/networkedgev1"
	"github.com/equinix/cli/internal/naming"
	"github.com/equinix/cli/internal/register"
	"github.com/spf13/cobra"
)

// TODO: Put service subcommands in separate packages to
// avoid variable naming collisions
var networkedgev1Debug bool

//go:embed descriptions/networkedgev1.json
var networkedgev1Descriptions []byte

// networkedgev1Cmd represents the networkedgev1 command. It is named after the
// canonical service name, with the versioned API name kept as an alias.
var networkedgev1Cmd = &cobra.Command{
	Use:     naming.CanonicalServiceName("networkedgev1"),
	Aliases: naming.ServiceAliases("networkedgev1"),
	Short:   "Manage Equinix networkedgev1 resources",
	Long: `Commands for managing Equinix networkedgev1 resources.

The networkedgev1 commands are dynamically generated based on the networkedgev1 API client,
providing access to all available API services.`,
	PersistentPreRun: func(cmd *cobra.Command, _ []string) {
		// Inject the client factory into the command context so that
		// it can be retrieved at execution time
		executionClientFactory := func() (register.APIClientInterface, error) {
			networkedgev1.SetDebug(networkedgev1Debug)
			return networkedgev1.NewClient()
		}
		cmd.SetContext(register.ContextWithClientFactory(cmd.Context(), executionClientFactory))
	},
}

func init() {
	registerService(networkedgev1Cmd, "networkedgev1")

	// Add common debug flag that will be inherited by all subcommands for networkedgev1
	networkedgev1Cmd.PersistentFlags().BoolVar(&networkedgev1Debug, "debug", false, "Enable debug logging for HTTP requests")

	// Add common format flag that will be inherited by all subcommands for networkedgev1
	networkedgev1Cmd.PersistentFlags().StringP("format", "f", "json", "Format to use for output (json or yaml)")

	// Load SDK descriptions for better command documentation
	if err := register.LoadDescriptions(networkedgev1Descriptions); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not load networkedgev1 descriptions: %v\n", err)
	}

	// Register commands at init time for help/discovery
	// We use a discovery client that doesn't require credentials for structure introspection
	// Actual API calls will validate credentials at runtime
	client, err := networkedgev1.NewClientForDiscovery()
	if err != nil {
		// If we can't even create a discovery client, log a warning but continue
		// Commands won't be available but the CLI won't crash
		fmt.Fprintf(os.Stderr, "Warning: Could not register networkedgev1 commands: %v\n", err)
		return
	}

	// Register all service commands dynamically
	err = register.ServiceCommands(networkedgev1Cmd, client, "networkedgev1")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to register networkedgev1 commands: %v\n", err)
	}

	// The versioned API name is already registered as an alias of the
	// canonical command name; add further aliases here as needed.
	//
	// Or add aliases to specific subcommands after registration:
	// if connectionsCmd, _, err := networkedgev1Cmd.Find([]string{"connections"}); err == nil {
	//     if createCmd, _, err := connectionsCmd.Find([]string{"create-connection"}); err == nil {
	//         createCmd.Aliases = []string{"create"}
	//     }
	// }
}
