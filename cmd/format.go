package cmd

import (
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// outputFormats are the values --format accepts.
var outputFormats = []string{"json", "yaml"}

// outputFormat is the value of a --format flag. Set rejects anything but
// json or yaml, so an invalid value fails while flags are parsed, before any
// command runs or any request is sent.
type outputFormat string

func (f *outputFormat) String() string { return string(*f) }

func (f *outputFormat) Set(v string) error {
	if slices.Contains(outputFormats, v) {
		*f = outputFormat(v)
		return nil
	}
	return fmt.Errorf("must be %s", strings.Join(outputFormats, " or "))
}

// Type is "string" so that FlagSet.GetString can read the flag and the help
// text stays the same.
func (f *outputFormat) Type() string { return "string" }

// addFormatFlag registers --format (-f) on flags, defaulting to json, and
// completes it with the accepted values. Every command that formats output
// uses it, so they all validate the flag the same way.
func addFormatFlag(cmd *cobra.Command, flags *pflag.FlagSet, f *outputFormat) {
	*f = "json"
	flags.VarP(f, "format", "f", "Format to use for output (json or yaml)")
	_ = cmd.RegisterFlagCompletionFunc("format",
		cobra.FixedCompletions(outputFormats, cobra.ShellCompDirectiveNoFileComp))
}
