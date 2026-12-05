package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xandr0x/veru/internal/versioning"
)

func init() {
	var suffix string
	prereleaseCmd := &cobra.Command{
		Use:     "prerelease",
		Aliases: []string{"pr"},
		Short:   "Calculate the next prerelease version",
		Long:    "Calculate the next prerelease version from Git history. Use --prerelease to start a series or set a numbered suffix.",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			version, err := versioning.Prerelease(cmd.Context(), suffix)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), tagPrefix+version.String())
			return err
		},
	}
	prereleaseCmd.Flags().StringVar(&suffix, "prerelease", "", "Prerelease series (rc) or explicit suffix (rc.1)")
	rootCmd.AddCommand(prereleaseCmd)
}
