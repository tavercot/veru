package cmd

import (
	"github.com/spf13/cobra"
	"github.com/tavercot/veru/internal/versioning"
)

var currentCmd = &cobra.Command{
	Use:   "current",
	Short: "Display the current semantic version",
	Long:  "Display the current semantic version based on Git tags.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		version, err := versioning.Current(cmd.Context())
		return printVersion(cmd, version, err)
	},
}

func init() {
	rootCmd.AddCommand(currentCmd)
}
