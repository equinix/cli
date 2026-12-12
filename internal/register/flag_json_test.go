package register

import (
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

type testFilter struct {
	Values []string `json:"values"`
}

type testSearch struct {
	And []testFilter `json:"and"`
}

func TestBuildStructFromFlagsReportsInvalidJSON(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr string
	}{
		{"malformed JSON", `not json`, "invalid character"},
		{"element of the wrong type", `[{"values":"x"}]`, "cannot unmarshal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{}
			cmd.Flags().String("req-and", "", "")
			if err := cmd.Flags().Set("req-and", tt.value); err != nil {
				t.Fatal(err)
			}

			_, err := buildStructFromFlags(cmd, "req", reflect.TypeOf(testSearch{}))
			if err == nil || !strings.Contains(err.Error(), "--req-and") || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("expected an error naming --req-and and containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestBuildStructFromFlagsValidJSON(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("req-and", "", "")
	if err := cmd.Flags().Set("req-and", `[{"values":["x"]}]`); err != nil {
		t.Fatal(err)
	}

	v, err := buildStructFromFlags(cmd, "req", reflect.TypeOf(testSearch{}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := v.Interface().(testSearch)
	if len(got.And) != 1 || len(got.And[0].Values) != 1 || got.And[0].Values[0] != "x" {
		t.Errorf("expected And to be parsed from --req-and, got %+v", got)
	}
}

// Slice and map flags are registered as "(JSON or string)" flags, and used to
// be dropped even when their JSON was valid.
func TestGetValueFromFlagParsesJSON(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("ops", "", "")
	cmd.Flags().String("labels", "", "")
	if err := cmd.Flags().Set("ops", `[{"values":["x"]}]`); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Flags().Set("labels", `{"env":"test"}`); err != nil {
		t.Fatal(err)
	}

	ops, err := getValueFromFlag(cmd, "ops", reflect.TypeOf([]testFilter{}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := ops.Interface().([]testFilter); len(got) != 1 || got[0].Values[0] != "x" {
		t.Errorf("expected one filter from --ops, got %+v", got)
	}

	labels, err := getValueFromFlag(cmd, "labels", reflect.TypeOf(map[string]string{}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := labels.Interface().(map[string]string); got["env"] != "test" {
		t.Errorf("expected env=test from --labels, got %+v", got)
	}
}

func TestGetValueFromFlagReportsInvalidJSON(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("ops", "", "")
	if err := cmd.Flags().Set("ops", `[{"values":"x"}]`); err != nil {
		t.Fatal(err)
	}

	_, err := getValueFromFlag(cmd, "ops", reflect.TypeOf([]testFilter{}))
	if err == nil || !strings.Contains(err.Error(), "--ops") {
		t.Errorf("expected an error naming --ops, got %v", err)
	}
}
