// Package format holds the --format flag and the output formats it selects.
package format

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.yaml.in/yaml/v4"
)

// Values are the values --format accepts.
var Values = []string{"json", "yaml"}

// Flag is the value of a --format flag. Set rejects anything but json or
// yaml, so an invalid value fails while flags are parsed, before any command
// runs or any request is sent.
type Flag string

// String returns the selected format.
func (f *Flag) String() string { return string(*f) }

// Set selects v, or returns an error if v is not one of Values.
func (f *Flag) Set(v string) error {
	if slices.Contains(Values, v) {
		*f = Flag(v)
		return nil
	}
	return fmt.Errorf("must be %s", strings.Join(Values, " or "))
}

// Type is "string" so that FlagSet.GetString can read the flag and the help
// text stays the same.
func (f *Flag) Type() string { return "string" }

// AddFlag registers --format (-f) on flags, defaulting to json, and completes
// it with the accepted values. Every command that formats output uses it, so
// they all validate the flag the same way.
func AddFlag(cmd *cobra.Command, flags *pflag.FlagSet, f *Flag) {
	*f = "json"
	flags.VarP(f, "format", "f", "Format to use for output (json or yaml)")
	_ = cmd.RegisterFlagCompletionFunc("format",
		cobra.FixedCompletions(Values, cobra.ShellCompDirectiveNoFileComp))
}

// Marshal renders v in the named format: indented JSON or YAML.
func Marshal(format string, v any) ([]byte, error) {
	switch format {
	case "json":
		return json.MarshalIndent(v, "", "  ")
	case "yaml":
		return yaml.Marshal(v)
	default:
		return nil, fmt.Errorf("unsupported --format %q: must be %s", format, strings.Join(Values, " or "))
	}
}
