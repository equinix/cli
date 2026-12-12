package cmd

import (
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/equinix/cli/internal/services"
)

// Each service needs a descriptions file, and a file without a service is
// left over and only adds to the binary.
func TestDescriptionFilesMatchServices(t *testing.T) {
	files, err := fs.Glob(descriptionFiles, "descriptions/*.json")
	if err != nil {
		t.Fatal(err)
	}
	var described []string
	for _, f := range files {
		described = append(described, strings.TrimSuffix(strings.TrimPrefix(f, "descriptions/"), ".json"))
	}
	var registered []string
	for _, svc := range services.All {
		registered = append(registered, svc.Name)
	}
	slices.Sort(described)
	slices.Sort(registered)
	if !slices.Equal(described, registered) {
		t.Errorf("descriptions/*.json = %v\nservices.All      = %v", described, registered)
	}
}
