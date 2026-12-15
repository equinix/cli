package cmd

import (
	"embed"
	"fmt"
	"os"

	"github.com/equinix/cli/internal/api"
	"github.com/equinix/cli/internal/format"
	"github.com/equinix/cli/internal/naming"
	"github.com/equinix/cli/internal/register"
	"github.com/equinix/cli/internal/services"
	"github.com/spf13/cobra"
)

// descriptionFiles holds the SDK descriptions of each service, as written by
// make update, at descriptions/<name>.json.
//
//go:embed descriptions/*.json
var descriptionFiles embed.FS

func init() {
	for _, svc := range services.All {
		registerService(newServiceCommand(svc), svc.Name)
	}
}

// newServiceCommand builds the command for one service. It is named after the
// canonical service name, with the versioned API name kept as an alias. Its
// subcommands are generated from the service's SDK client.
func newServiceCommand(svc services.Service) *cobra.Command {
	var debug bool
	cmd := &cobra.Command{
		Use:     naming.CanonicalServiceName(svc.Name),
		Aliases: naming.ServiceAliases(svc.Name),
		Short:   fmt.Sprintf("Manage Equinix %s resources", svc.Name),
		Long: fmt.Sprintf(`Commands for managing Equinix %[1]s resources.

The %[1]s commands are dynamically generated based on the %[1]s API client,
providing access to all available API services.`, svc.Name),
		PersistentPreRun: func(cmd *cobra.Command, _ []string) {
			// The client is built only when a command runs, so that help and
			// discovery don't need credentials.
			factory := func() (register.APIClientInterface, error) {
				var opts []api.ClientOption
				if debug {
					opts = append(opts, api.WithDebug())
				}
				return svc.Client(opts...)
			}
			cmd.SetContext(register.ContextWithClientFactory(cmd.Context(), factory))
		},
	}

	cmd.PersistentFlags().BoolVar(&debug, "debug", false, "Enable debug logging for HTTP requests")
	format.AddFlag(cmd, cmd.PersistentFlags(), new(format.Flag))

	if descriptions, err := descriptionFiles.ReadFile("descriptions/" + svc.Name + ".json"); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not read %s descriptions: %v\n", svc.Name, err)
	} else if err := register.LoadDescriptions(descriptions); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not load %s descriptions: %v\n", svc.Name, err)
	}

	// Commands are registered at startup from a client without credentials,
	// for help and discovery. A failure leaves the service without commands
	// instead of stopping the CLI.
	client, err := svc.DiscoveryClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Could not register %s commands: %v\n", svc.Name, err)
		return cmd
	}
	if err := register.ServiceCommands(cmd, client, svc.Name); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to register %s commands: %v\n", svc.Name, err)
	}
	return cmd
}
