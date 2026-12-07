package cmd

import (
	"github.com/spf13/cobra"
	"github.com/tavercot/veru/internal/versioning"
)

func init() {
	var suffix string
	prereleaseCmd := &cobra.Command{
		Use:     "prerelease",
		Aliases: []string{"pr"},
		Short:   "Calculate the next prerelease version",
		Long:    "Calculate the next prerelease version from Git history. An explicit numbered suffix sets the counter as supplied, even if it matches the current prerelease.",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			version, err := versioning.Prerelease(cmd.Context(), suffix)
			return printVersion(cmd, version, err)
		},
	}
	prereleaseCmd.Flags().StringVar(&suffix, "prerelease", "", "Prerelease series (rc) or explicit suffix (rc.1)")
	rootCmd.AddCommand(prereleaseCmd)
}
