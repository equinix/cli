// Package main provides a CLI tool to extract SDK descriptions
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/equinix/cli/internal/parser"
)

func main() {
	sdkPath := flag.String("sdk-path", "", "Path to the SDK source directory (required)")
	service := flag.String("service", "", "SDK service package name, such as fabricv4 (required)")
	outputFile := flag.String("output", "", "Output Go file path (default internal/descriptions/<service>_gen.go)")
	flag.Parse()

	if *sdkPath == "" || *service == "" {
		fmt.Fprintln(os.Stderr, "Error: --sdk-path and --service are required")
		flag.Usage()
		os.Exit(1)
	}

	if *outputFile == "" {
		*outputFile = "internal/descriptions/" + *service + "_gen.go"
	}

	fmt.Printf("Extracting descriptions from SDK at: %s\n", *sdkPath)
	descriptions, err := parser.ExtractDescriptions(*sdkPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error extracting descriptions: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d services\n", len(descriptions.Services))
	for name, service := range descriptions.Services {
		fmt.Printf("  - %s: %d methods, %d types\n", name, len(service.Methods), len(service.Types))
	}
	fmt.Printf("Found %d global types\n", len(descriptions.Types))

	fmt.Printf("Saving descriptions to: %s\n", *outputFile)
	if err := descriptions.WriteGoFile(*service, *outputFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving descriptions: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Successfully extracted and saved SDK descriptions")
}
