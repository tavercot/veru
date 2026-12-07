package cmd

import (
	"github.com/spf13/cobra"
	"github.com/tavercot/veru/internal/versioning"
)

var patchCmd = &cobra.Command{
	Use:   "patch",
	Short: "Display the next patch version",
	Long:  "Display the next patch version. If the current version is a prerelease, display its stable version.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		version, err := versioning.Patch(cmd.Context())
		return printVersion(cmd, version, err)
	},
}

func init() {
	rootCmd.AddCommand(patchCmd)
}
