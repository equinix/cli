package parser

import (
	"strings"
	"testing"
)

func TestGenerateGoLeavesOutEmptyEntries(t *testing.T) {
	d := &SDKDescriptions{
		Services: map[string]ServiceDescriptions{
			"ports": {
				Methods: map[string]MethodDescription{
					"GetPorts":        {ShortDescription: "List ports"},
					"GetPortsExecute": {ShortDescription: "executes the request"},
				},
				Types: map[string]TypeDescription{
					"ApiGetPortsRequest": {Fields: map[string]FieldDescription{"ctx": {}}},
				},
			},
			"plumbing-only": {
				Methods: map[string]MethodDescription{"DoExecute": {ShortDescription: "executes the request"}},
			},
		},
		Types: map[string]TypeDescription{
			"Port": {Fields: map[string]FieldDescription{
				"Name": {Description: "port name"},
				"Vlan": {},
			}},
			"Empty":     {Fields: map[string]FieldDescription{"X": {}}},
			"APIClient": {Fields: map[string]FieldDescription{"common": {Description: "Reuse a single struct"}}},
		},
	}
	src, err := d.GenerateGo("test")
	if err != nil {
		t.Fatal(err)
	}
	out := string(src)
	for _, want := range []string{`"GetPorts"`, `"List ports"`, `"Port"`, `"port name"`} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %s:\n%s", want, out)
		}
	}
	for _, unwanted := range []string{"GetPortsExecute", "ApiGetPortsRequest", `"Vlan"`, `"Empty"`, "APIClient", "plumbing-only"} {
		if strings.Contains(out, unwanted) {
			t.Errorf("output keeps %s:\n%s", unwanted, out)
		}
	}
}
