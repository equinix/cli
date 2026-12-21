package cmd

import (
	"github.com/spf13/cobra"
)

var docsCmd = &cobra.Command{
	Use:   `docs <destination>`,
	Short: "Generate markdown documentation for this CLI",
	Long: `Generates the command reference as Markdown in the specified directory, in folders that follow the command tree.

Each resource (such as "equinix fabric ports") gets one page with a section for each of its commands. index.md is the root command's page.`,
	Example: `  # Generate documentation in the ./docs directory:
  equinix docs ./docs`,

	DisableFlagsInUseLine: true,
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	RunE: func(cmd *cobra.Command, args []string) error {
		dest := args[0]
		n, err := docsTree{root: cmd.Parent()}.generate(dest)
		if err != nil {
			return err
		}
		cmd.PrintErrf("wrote %d pages to %s\n", n, dest)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(docsCmd)
}
