package accessv1

import (
	"github.com/equinix/cli/internal/api"
	"github.com/equinix/equinix-sdk-go/services/accessv1"
)

var debugMode bool

// SetDebug enables or disables debug mode for HTTP requests
func SetDebug(enabled bool) {
	debugMode = enabled
}

// NewClient creates a new accessv1 API client using the standard
// authentication configuration from internal/api
func NewClient() (*accessv1.APIClient, error) {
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

	// Configure the accessv1 client
	configuration := accessv1.NewConfiguration()
	configuration.HTTPClient = stdClient.HTTPClient
	configuration.AddDefaultHeader("X-SOURCE", "equinix-cli")

	return accessv1.NewAPIClient(configuration), nil
}

// NewClientForDiscovery creates a accessv1 API client for command discovery
// This is used at CLI initialization time to register commands without requiring credentials
func NewClientForDiscovery() (*accessv1.APIClient, error) {
	// Create a basic client with no authentication for structure discovery only
	configuration := accessv1.NewConfiguration()
	return accessv1.NewAPIClient(configuration), nil
}
