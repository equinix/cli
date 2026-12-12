package register

import (
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

type testInner struct {
	Name *string `json:"name,omitempty"`
}

type testOuter struct {
	Inner *testInner `json:"inner,omitempty"`
	Count *int32     `json:"count,omitempty"`
}

// Flags exist only for leaf fields ("req-inner-name"), never for the struct
// itself ("req-inner"), so a nested struct must be built when any of its
// child flags changed.
func TestBuildStructFromFlagsNestedStruct(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("req-inner-name", "", "")
	cmd.Flags().Int("req-count", 0, "")
	if err := cmd.Flags().Set("req-inner-name", "router-1"); err != nil {
		t.Fatal(err)
	}

	v, err := buildStructFromFlags(cmd, "req", reflect.TypeOf(testOuter{}))
	if err != nil {
		t.Fatal(err)
	}
	got := v.Interface().(testOuter)

	if got.Inner == nil || got.Inner.Name == nil || *got.Inner.Name != "router-1" {
		t.Errorf("expected Inner.Name to be set from --req-inner-name, got %+v", got.Inner)
	}
	if got.Count != nil {
		t.Errorf("expected Count to stay unset, got %d", *got.Count)
	}
}

func TestBuildStructFromFlagsNestedStructUnset(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("req-inner-name", "", "")
	cmd.Flags().Int("req-count", 0, "")
	if err := cmd.Flags().Set("req-count", "3"); err != nil {
		t.Fatal(err)
	}

	v, err := buildStructFromFlags(cmd, "req", reflect.TypeOf(testOuter{}))
	if err != nil {
		t.Fatal(err)
	}
	got := v.Interface().(testOuter)

	if got.Inner != nil {
		t.Errorf("expected Inner to stay nil when none of its flags changed, got %+v", got.Inner)
	}
	if got.Count == nil || *got.Count != 3 {
		t.Errorf("expected Count 3 from --req-count, got %v", got.Count)
	}
}
