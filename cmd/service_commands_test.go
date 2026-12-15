package cmd

import (
	"slices"
	"testing"

	"github.com/equinix/cli/internal/descriptions"
	"github.com/equinix/cli/internal/services"
)

// Each service needs generated descriptions for its help text, and
// descriptions without a service are left over and only add to the binary.
func TestDescriptionsMatchServices(t *testing.T) {
	var registered []string
	for _, svc := range services.All {
		registered = append(registered, svc.Name)
	}
	slices.Sort(registered)
	if described := descriptions.Names(); !slices.Equal(described, registered) {
		t.Errorf("internal/descriptions = %v\nservices.All          = %v", described, registered)
	}
}
