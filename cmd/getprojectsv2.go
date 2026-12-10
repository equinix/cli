package cmd

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/equinix/cli/internal/getprojectsv2"
	"github.com/equinix/cli/internal/naming"
	"github.com/equinix/cli/internal/register"
	"github.com/spf13/cobra"
)

// TODO: Put service subcommands in separate packages to
// avoid variable naming collisions
var getprojectsv2Debug bool

//go:embed descriptions/getprojectsv2.json
var getprojectsv2Descriptions []byte

// getprojectsv2Cmd represents the getprojectsv2 command. It is named after the
// canonical service name, with the versioned API name kept as an alias.
var getprojectsv2Cmd = &cobra.Command{
	Use:     naming.CanonicalServiceName("getprojectsv2"),
	Aliases: naming.ServiceAliases("getprojectsv2"),
	Short:   "Manage Equinix getprojectsv2 resources",
	Long: `Commands for managing Equinix getprojectsv2 resources.

The getprojectsv2 commands are dynamically generated based on the getprojectsv2 API client,
providing access to all available API services.`,
	PersistentPreRun: func(cmd *cobra.Command, _ []string) {
		// Inject the client factory into the command context so that
		// it can be retrieved at execution time
		executionClientFactory := func() (register.APIClientInterface, error) {
			getprojectsv2.SetDebug(getprojectsv2Debug)
			return getprojectsv2.NewClient()
		}
		cmd.SetContext(register.ContextWithClientFactory(cmd.Context(), executionClientFactory))
	},
}

func init() {
	registerService(getprojectsv2Cmd, "getprojectsv2")

	// Add common debug flag that will be inherited by all subcommands for getprojectsv2
	getprojectsv2Cmd.PersistentFlags().BoolVar(&getprojectsv2Debug, "debug", false, "Enable debug logging for HTTP requests")

	// Add common format flag that will be inherited by all subcommands for getprojectsv2
	getprojectsv2Cmd.PersistentFlags().StringP("format", "f", "json", "Format to use for output (json or yaml)")

	// Load SDK descriptions for better command documentation
	if err := register.LoadDescriptions(getprojectsv2Descriptions); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not load getprojectsv2 descriptions: %v\n", err)
	}

	// Register commands at init time for help/discovery
	// We use a discovery client that doesn't require credentials for structure introspection
	// Actual API calls will validate credentials at runtime
	client, err := getprojectsv2.NewClientForDiscovery()
	if err != nil {
		// If we can't even create a discovery client, log a warning but continue
		// Commands won't be available but the CLI won't crash
		fmt.Fprintf(os.Stderr, "Warning: Could not register getprojectsv2 commands: %v\n", err)
		return
	}

	// Register all service commands dynamically
	err = register.ServiceCommands(getprojectsv2Cmd, client, "getprojectsv2")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to register getprojectsv2 commands: %v\n", err)
	}

	// The versioned API name is already registered as an alias of the
	// canonical command name; add further aliases here as needed.
	//
	// Or add aliases to specific subcommands after registration:
	// if connectionsCmd, _, err := getprojectsv2Cmd.Find([]string{"connections"}); err == nil {
	//     if createCmd, _, err := connectionsCmd.Find([]string{"create-connection"}); err == nil {
	//         createCmd.Aliases = []string{"create"}
	//     }
	// }
}
