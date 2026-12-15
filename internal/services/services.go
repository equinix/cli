// Package services lists the Equinix API services the CLI exposes and builds
// their SDK clients. Onboarding a service is one line in catalog.go plus its
// descriptions file; see DEVELOPMENT.md.
package services

import (
	"fmt"
	"net/http"
	"reflect"

	"github.com/equinix/cli/internal/api"
)

// Service is one Equinix API service, such as fabricv4.
type Service struct {
	// Name is the versioned API name, which is also the SDK package name and
	// the name of the service's descriptions file.
	Name string

	// newClient builds the SDK client. A nil HTTP client gives a client
	// without credentials, which is enough to discover the commands.
	newClient func(*http.Client) (any, error)
}

// DiscoveryClient returns a client without credentials, for registering the
// service's commands at startup.
func (s Service) DiscoveryClient() (any, error) {
	return s.newClient(nil)
}

// Client returns an authenticated client using the standard configuration
// from internal/api.
func (s Service) Client(opts ...api.ClientOption) (any, error) {
	std, err := api.NewStandardClient(opts...)
	if err != nil {
		return nil, err
	}
	return s.newClient(std.HTTPClient)
}

// configuration is what every SDK package's *Configuration provides. Go
// constraints can't name struct fields, so define sets HTTPClient by
// reflection; TestCatalog checks that every service has it.
type configuration interface {
	AddDefaultHeader(key, value string)
}

// define describes a service by its SDK package's constructors, for example
//
//	define("fabricv4", fabricv4.NewConfiguration, fabricv4.NewAPIClient)
//
// The type parameters are inferred, so a mismatched pair fails to compile.
func define[C configuration, A any](name string, newConfig func() C, newClient func(C) A) Service {
	return Service{
		Name: name,
		newClient: func(hc *http.Client) (any, error) {
			cfg := newConfig()
			if hc != nil {
				if err := setHTTPClient(cfg, hc); err != nil {
					return nil, fmt.Errorf("%s: %w", name, err)
				}
				cfg.AddDefaultHeader("X-SOURCE", "equinix-cli")
			}
			return newClient(cfg), nil
		},
	}
}

func setHTTPClient(cfg any, hc *http.Client) error {
	v := reflect.ValueOf(cfg)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("configuration is %T, want a pointer to a struct", cfg)
	}
	f := v.Elem().FieldByName("HTTPClient")
	if !f.IsValid() || !f.CanSet() || f.Type() != reflect.TypeFor[*http.Client]() {
		return fmt.Errorf("configuration %T has no HTTPClient *http.Client field", cfg)
	}
	f.Set(reflect.ValueOf(hc))
	return nil
}
