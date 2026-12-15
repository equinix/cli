// Package descriptions holds the SDK documentation the CLI shows in help
// text: method summaries, parameter names and field descriptions.
//
// The data is generated Go, one <service>_gen.go file per service, written by
// make update. It is made only of slices, structs and strings, sorted by name,
// so the linker lays it out in the binary and nothing is parsed or allocated
// at startup. Maps would be built at startup instead, which is why lookups use
// binary search.
package descriptions

import (
	"cmp"
	"slices"

	"github.com/equinix/cli/internal/parser"
)

// Package is the documentation of one SDK service package, such as fabricv4.
type Package struct {
	// Services are the package's API services, such as "ports", sorted by
	// Name.
	Services []Service
	// Types are the package's model types, sorted by Name.
	Types []Type
}

// Service is one API service of a package.
type Service struct {
	Name    string
	Methods []Method // sorted by Name
	Types   []Type   // sorted by Name
}

// Method documents a builder method, such as GetPorts.
type Method struct {
	Name   string
	Short  string
	Long   string
	Params []parser.ParameterDescription
}

// Type documents the fields of a model type.
type Type struct {
	Name   string
	Fields []Field // sorted by Name
}

// Field documents one field of a model type.
type Field struct {
	Name        string
	Description string
}

var packages = map[string]*Package{}

// register is called by the init function of each generated file.
func register(name string, p *Package) {
	packages[name] = p
}

// For returns the documentation of the named service package, or nil.
func For(name string) *Package {
	return packages[name]
}

// Names returns the names of the packages that have documentation, sorted.
func Names() []string {
	names := make([]string, 0, len(packages))
	for name := range packages {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// Method returns the documentation of a service's builder method.
func (p *Package) Method(service, method string) (*Method, bool) {
	if p == nil {
		return nil, false
	}
	s, ok := find(p.Services, service, func(s *Service) string { return s.Name })
	if !ok {
		return nil, false
	}
	return find(s.Methods, method, func(m *Method) string { return m.Name })
}

// FieldDescription returns the description of a model type's field. It looks
// in the package's types first, then in each service's types. The generator
// leaves out fields with no description, so the first description found is
// the first non-empty one.
func (p *Package) FieldDescription(typeName, fieldName string) string {
	if p == nil {
		return ""
	}
	if d, ok := fieldIn(p.Types, typeName, fieldName); ok {
		return d
	}
	for i := range p.Services {
		if d, ok := fieldIn(p.Services[i].Types, typeName, fieldName); ok {
			return d
		}
	}
	return ""
}

func fieldIn(types []Type, typeName, fieldName string) (string, bool) {
	t, ok := find(types, typeName, func(t *Type) string { return t.Name })
	if !ok {
		return "", false
	}
	f, ok := find(t.Fields, fieldName, func(f *Field) string { return f.Name })
	if !ok {
		return "", false
	}
	return f.Description, true
}

// find binary-searches a slice sorted by key.
func find[T any](items []T, name string, key func(*T) string) (*T, bool) {
	i, ok := slices.BinarySearchFunc(items, name, func(item T, name string) int {
		return cmp.Compare(key(&item), name)
	})
	if !ok {
		return nil, false
	}
	return &items[i], true
}
