package cmd

import (
	"github.com/spf13/cobra"
	"github.com/tavercot/veru/internal/versioning"
)

var majorCmd = &cobra.Command{
	Use:   "major",
	Short: "Display the next major version",
	Long:  "Display the next semantic version with the major version incremented.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		version, err := versioning.Major(cmd.Context())
		return printVersion(cmd, version, err)
	},
}

func init() {
	rootCmd.AddCommand(majorCmd)
}
