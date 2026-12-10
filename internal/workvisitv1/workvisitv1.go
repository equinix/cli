package workvisitv1

import (
	"github.com/equinix/cli/internal/api"
	"github.com/equinix/equinix-sdk-go/services/workvisitv1"
)

var debugMode bool

// SetDebug enables or disables debug mode for HTTP requests
func SetDebug(enabled bool) {
	debugMode = enabled
}

// NewClient creates a new workvisitv1 API client using the standard
// authentication configuration from internal/api
func NewClient() (*workvisitv1.APIClient, error) {
	// Build client options based on debug mode
	var opts []api.ClientOption
	if debugMode {
		opts = append(opts, api.WithDebug())
	}

	// Use the standard client setup for authentication
	stdClient, err := api.NewStandardClient(opts...)

	if err != nil {
		return nil, err
	}

	// Configure the workvisitv1 client
	configuration := workvisitv1.NewConfiguration()
	configuration.HTTPClient = stdClient.HTTPClient
	configuration.AddDefaultHeader("X-SOURCE", "equinix-cli")

	return workvisitv1.NewAPIClient(configuration), nil
}

// NewClientForDiscovery creates a workvisitv1 API client for command discovery
// This is used at CLI initialization time to register commands without requiring credentials
func NewClientForDiscovery() (*workvisitv1.APIClient, error) {
	// Create a basic client with no authentication for structure discovery only
	configuration := workvisitv1.NewConfiguration()
	return workvisitv1.NewAPIClient(configuration), nil
}
