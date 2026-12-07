package cmd

import (
	"github.com/spf13/cobra"
	"github.com/tavercot/veru/internal/versioning"
)

var nextCmd = &cobra.Command{
	Use:   "next",
	Short: "Calculate the next semantic version",
	Long:  "Calculate the next semantic version based on Git tags and conventional commits.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		version, err := versioning.Next(cmd.Context())
		return printVersion(cmd, version, err)
	},
}

func init() {
	rootCmd.AddCommand(nextCmd)
}
