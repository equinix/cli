package services

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// define sets HTTPClient by reflection, so a service whose SDK configuration
// lacks the field would fail only when a command runs. This catches it here.
func TestCatalog(t *testing.T) {
	if len(All) == 0 {
		t.Fatal("no services")
	}
	names := make([]string, 0, len(All))
	for _, svc := range All {
		names = append(names, svc.Name)

		client, err := svc.DiscoveryClient()
		if err != nil || client == nil {
			t.Errorf("%s: discovery client = %v, %v", svc.Name, client, err)
			continue
		}

		hc := &http.Client{}
		client, err = svc.newClient(hc)
		if err != nil {
			t.Errorf("%s: %v", svc.Name, err)
			continue
		}
		cfg := configOf(t, client)
		if got := cfg.FieldByName("HTTPClient").Interface(); got != hc {
			t.Errorf("%s: HTTPClient = %v, want the client passed in", svc.Name, got)
		}
		headers, _ := cfg.FieldByName("DefaultHeader").Interface().(map[string]string)
		if headers["X-SOURCE"] != "equinix-cli" {
			t.Errorf("%s: X-SOURCE header = %q, want equinix-cli", svc.Name, headers["X-SOURCE"])
		}
	}
	if !slices.IsSorted(names) {
		t.Errorf("All is not sorted by name: %v", names)
	}
	if len(slices.Compact(slices.Clone(names))) != len(names) {
		t.Errorf("All has duplicate names: %v", names)
	}
}

// configOf returns the *Configuration struct an SDK APIClient was built with.
func configOf(t *testing.T, client any) reflect.Value {
	t.Helper()
	m := reflect.ValueOf(client).MethodByName("GetConfig")
	if !m.IsValid() {
		t.Fatalf("%T has no GetConfig method", client)
	}
	return m.Call(nil)[0].Elem()
}

func TestSetHTTPClientRejectsConfigWithoutField(t *testing.T) {
	type noField struct{}
	err := setHTTPClient(&noField{}, &http.Client{})
	if err == nil || !strings.Contains(err.Error(), "no HTTPClient") {
		t.Errorf("error = %v, want one naming the missing field", err)
	}
}
