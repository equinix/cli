package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestServiceNames(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"zetav1", "alphav2"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "client.go"), []byte("package x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A directory without Go code and a plain file are not services.
	if err := os.Mkdir(filepath.Join(dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".openapi-generator-ignore"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := serviceNames(dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"alphav2", "zetav1"}; !slices.Equal(got, want) {
		t.Errorf("serviceNames = %v, want %v", got, want)
	}
}

func TestRenderRoundTrip(t *testing.T) {
	names := []string{"alphav2", "zetav1"}
	src, err := render(names)
	if err != nil {
		t.Fatal(err)
	}
	if got := catalogNames(string(src)); !slices.Equal(got, names) {
		t.Errorf("catalogNames = %v, want %v", got, names)
	}
	for _, line := range []string{
		`"github.com/equinix/equinix-sdk-go/services/alphav2"`,
		`define("zetav1", zetav1.NewConfiguration, zetav1.NewAPIClient),`,
	} {
		if !strings.Contains(string(src), line) {
			t.Errorf("rendered catalog lacks %s", line)
		}
	}
}
