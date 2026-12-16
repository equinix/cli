// Command sync-catalog rewrites internal/services/catalog.go so that it lists
// every service package in the SDK. It adds new services and removes services
// that the SDK no longer has.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/template"
)

const sdkImport = "github.com/equinix/equinix-sdk-go/services"

var catalogTemplate = template.Must(template.New("catalog").Parse(`package services

import (
{{- range .}}
	"` + sdkImport + `/{{.}}"
{{- end}}
)

// All lists every service the CLI exposes, sorted by name. The sync-catalog
// command writes this file from the SDK; see DEVELOPMENT.md.
var All = []Service{
{{- range .}}
	define("{{.}}", {{.}}.NewConfiguration, {{.}}.NewAPIClient),
{{- end}}
}
`))

func main() {
	sdkPath := flag.String("sdk-path", "", "Path to the SDK services directory (required)")
	catalogPath := flag.String("catalog", "internal/services/catalog.go", "Catalog file to write")
	flag.Parse()

	if *sdkPath == "" {
		fmt.Fprintln(os.Stderr, "Error: --sdk-path is required")
		flag.Usage()
		os.Exit(1)
	}

	names, err := serviceNames(*sdkPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	old, err := os.ReadFile(*catalogPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	oldNames := catalogNames(string(old))

	src, err := render(names)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*catalogPath, src, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	for _, n := range names {
		if !slices.Contains(oldNames, n) {
			fmt.Printf("Added service to the catalog: %s\n", n)
		}
	}
	for _, n := range oldNames {
		if !slices.Contains(names, n) {
			fmt.Printf("Removed service from the catalog: %s\n", n)
		}
	}
}

// serviceNames returns the sorted names of the directories that hold Go code.
func serviceNames(sdkPath string) ([]string, error) {
	entries, err := os.ReadDir(sdkPath)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		goFiles, err := filepath.Glob(filepath.Join(sdkPath, e.Name(), "*.go"))
		if err != nil {
			return nil, err
		}
		if len(goFiles) > 0 {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("no service packages in %s", sdkPath)
	}
	slices.Sort(names)
	return names, nil
}

// catalogNames returns the service names in an existing catalog file.
func catalogNames(src string) []string {
	var names []string
	for _, line := range strings.Split(src, "\n") {
		rest, ok := strings.CutPrefix(line, "\tdefine(\"")
		if !ok {
			continue
		}
		if name, _, ok := strings.Cut(rest, "\""); ok {
			names = append(names, name)
		}
	}
	return names
}

func render(names []string) ([]byte, error) {
	var buf bytes.Buffer
	if err := catalogTemplate.Execute(&buf, names); err != nil {
		return nil, err
	}
	return format.Source(buf.Bytes())
}
