package format

import (
	"slices"
	"testing"

	"github.com/spf13/cobra"
)

func TestFlagSet(t *testing.T) {
	for _, v := range Values {
		var f Flag
		if err := f.Set(v); err != nil {
			t.Errorf("Set(%q) = %v, want nil", v, err)
		}
		if f.String() != v {
			t.Errorf("after Set(%q), String() = %q", v, f.String())
		}
	}

	f := Flag("json")
	err := f.Set("xml")
	if want := "must be json or yaml"; err == nil || err.Error() != want {
		t.Errorf("Set(xml) = %v, want %q", err, want)
	}
	if f != "json" {
		t.Errorf("a rejected Set changed the value to %q", f)
	}
}

func TestAddFlag(t *testing.T) {
	cmd := &cobra.Command{Use: "test"}
	var f Flag
	AddFlag(cmd, cmd.Flags(), &f)

	if f != "json" {
		t.Errorf("default = %q, want json", f)
	}
	if err := cmd.Flags().Parse([]string{"-f", "yaml"}); err != nil {
		t.Fatalf("parse -f yaml: %v", err)
	}
	if got, _ := cmd.Flags().GetString("format"); got != "yaml" {
		t.Errorf("GetString(format) = %q, want yaml", got)
	}
	if err := cmd.Flags().Parse([]string{"--format", "xml"}); err == nil {
		t.Error("parse --format xml succeeded, want an error")
	}

	complete, ok := cmd.GetFlagCompletionFunc("format")
	if !ok {
		t.Fatal("no completion registered for --format")
	}
	got, directive := complete(cmd, nil, "")
	if !slices.Equal(got, Values) || directive != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("completions = %v, %v; want %v, no file completion", got, directive, Values)
	}
}

func TestMarshal(t *testing.T) {
	v := map[string]any{"id": "abc"}
	for format, want := range map[string]string{
		"json": "{\n  \"id\": \"abc\"\n}",
		"yaml": "id: abc\n",
	} {
		got, err := Marshal(format, v)
		if err != nil {
			t.Fatalf("Marshal(%s): %v", format, err)
		}
		if string(got) != want {
			t.Errorf("Marshal(%s) = %q, want %q", format, got, want)
		}
	}
	if _, err := Marshal("xml", v); err == nil {
		t.Error("Marshal(xml) succeeded, want an error")
	}
}
