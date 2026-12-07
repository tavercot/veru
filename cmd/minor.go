package cmd

import (
	"github.com/spf13/cobra"
	"github.com/tavercot/veru/internal/versioning"
)

var minorCmd = &cobra.Command{
	Use:   "minor",
	Short: "Display the next minor version",
	Long:  "Display the next semantic version with the minor version incremented.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		version, err := versioning.Minor(cmd.Context())
		return printVersion(cmd, version, err)
	},
}

func init() {
	rootCmd.AddCommand(minorCmd)
}
