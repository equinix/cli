package descriptions

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/equinix/cli/internal/parser"
)

var testPackage = &Package{
	Services: []Service{
		{Name: "ports", Methods: []Method{
			{Name: "GetPortByUuid", Short: "Get port"},
			{Name: "GetPorts", Short: "List ports", Params: []parser.ParameterDescription{{Name: "limit"}}},
		}, Types: []Type{
			{Name: "Local", Fields: []Field{{Name: "Id", Description: "service-level"}}},
			{Name: "Port", Fields: []Field{{Name: "Vlan", Description: "service-level vlan"}}},
		}},
	},
	Types: []Type{
		{Name: "Port", Fields: []Field{{Name: "Name", Description: "port name"}, {Name: "Uuid", Description: "port uuid"}}},
	},
}

func TestMethod(t *testing.T) {
	m, ok := testPackage.Method("ports", "GetPorts")
	if !ok || m.Short != "List ports" || len(m.Params) != 1 {
		t.Errorf("Method(ports, GetPorts) = %+v, %v", m, ok)
	}
	for _, c := range [][2]string{{"ports", "Missing"}, {"missing", "GetPorts"}} {
		if m, ok := testPackage.Method(c[0], c[1]); ok {
			t.Errorf("Method(%s, %s) = %+v, want not found", c[0], c[1], m)
		}
	}
	var nilPackage *Package
	if _, ok := nilPackage.Method("ports", "GetPorts"); ok {
		t.Error("a nil package found a method")
	}
}

func TestFieldDescription(t *testing.T) {
	for _, c := range []struct{ typ, field, want string }{
		{"Port", "Uuid", "port uuid"},
		{"Port", "Name", "port name"},
		{"Local", "Id", "service-level"}, // falls back to the service's types
		// The package's Port has no Vlan field (the generator leaves out
		// empty ones), so the lookup goes on to the service's Port.
		{"Port", "Vlan", "service-level vlan"},
		{"Port", "Missing", ""},
		{"Missing", "Uuid", ""},
	} {
		if got := testPackage.FieldDescription(c.typ, c.field); got != c.want {
			t.Errorf("FieldDescription(%s, %s) = %q, want %q", c.typ, c.field, got, c.want)
		}
	}
	var nilPackage *Package
	if got := nilPackage.FieldDescription("Port", "Uuid"); got != "" {
		t.Errorf("a nil package returned %q", got)
	}
}

// The lookups binary-search, so every list in the generated data must be
// sorted by name with no duplicates.
func TestGeneratedDataIsSorted(t *testing.T) {
	strictlySorted := func(names []string) bool {
		for i := 1; i < len(names); i++ {
			if names[i-1] >= names[i] {
				return false
			}
		}
		return true
	}
	typesSorted := func(where string, types []Type) {
		if !strictlySorted(namesOf(types, func(t Type) string { return t.Name })) {
			t.Errorf("%s: types are not sorted", where)
		}
		for _, ty := range types {
			if !strictlySorted(namesOf(ty.Fields, func(f Field) string { return f.Name })) {
				t.Errorf("%s: fields of %s are not sorted", where, ty.Name)
			}
		}
	}
	for _, name := range Names() {
		p := For(name)
		if !strictlySorted(namesOf(p.Services, func(s Service) string { return s.Name })) {
			t.Errorf("%s: services are not sorted", name)
		}
		typesSorted(name, p.Types)
		for _, s := range p.Services {
			if !strictlySorted(namesOf(s.Methods, func(m Method) string { return m.Name })) {
				t.Errorf("%s/%s: methods are not sorted", name, s.Name)
			}
			typesSorted(name+"/"+s.Name, s.Types)
		}
	}
}

// The generator leaves out what adds nothing: empty field descriptions, types
// with no described fields, the ...Execute methods and the SDK's plumbing
// types.
func TestGeneratedDataHasNoEmptyEntries(t *testing.T) {
	checkTypes := func(where string, types []Type) {
		for _, ty := range types {
			if len(ty.Fields) == 0 {
				t.Errorf("%s: type %s has no fields", where, ty.Name)
			}
			if slices.Contains([]string{"APIClient", "APIResponse", "BasicAuth", "Configuration"}, ty.Name) {
				t.Errorf("%s: plumbing type %s is kept", where, ty.Name)
			}
			for _, f := range ty.Fields {
				if f.Description == "" {
					t.Errorf("%s: %s.%s has no description", where, ty.Name, f.Name)
				}
			}
		}
	}
	for _, name := range Names() {
		p := For(name)
		checkTypes(name, p.Types)
		for _, s := range p.Services {
			if len(s.Methods) == 0 && len(s.Types) == 0 {
				t.Errorf("%s/%s: service is empty", name, s.Name)
			}
			for _, m := range s.Methods {
				if strings.HasSuffix(m.Name, "Execute") {
					t.Errorf("%s/%s: %s is kept", name, s.Name, m.Name)
				}
			}
			checkTypes(name+"/"+s.Name, s.Types)
		}
	}
}

func namesOf[T any](items []T, name func(T) string) []string {
	names := make([]string, len(items))
	for i, item := range items {
		names[i] = name(item)
	}
	return names
}

// The generated files must match what the SDK version in go.mod generates, so
// an SDK upgrade without make update fails here instead of shipping stale
// help text.
func TestGeneratedFilesMatchSDK(t *testing.T) {
	if testing.Short() {
		t.Skip("extracts every service from the SDK source")
	}
	// Not finding the SDK fails rather than skips: a skip would let CI pass
	// without checking anything. -short is the way to opt out.
	out, err := exec.Command("go", "list", "-f", "{{.Dir}}", "-m", "github.com/equinix/equinix-sdk-go").Output()
	if err != nil {
		t.Fatalf("can't locate the SDK source (run with -short to skip): %v", err)
	}
	dir := strings.TrimSpace(string(out))
	if dir == "" {
		// go list reports no directory when the module isn't downloaded.
		t.Fatal("the SDK module isn't downloaded: run go mod download, or run with -short to skip")
	}
	sdk := filepath.Join(dir, "services")

	files, err := filepath.Glob("*_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	var generated []string
	for _, f := range files {
		generated = append(generated, strings.TrimSuffix(f, "_gen.go"))
	}
	if !slices.Equal(generated, Names()) {
		t.Errorf("files %v register %v", generated, Names())
	}

	for _, name := range generated {
		d, err := parser.ExtractDescriptions(filepath.Join(sdk, name))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		want, err := d.GenerateGo(name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		got, err := os.ReadFile(name + "_gen.go")
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s_gen.go is out of date with the SDK; run make update SERVICE=%s", name, name)
		}
	}
}
