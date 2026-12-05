package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xandr0x/veru/internal/versioning"
)

var nextCmd = &cobra.Command{
	Use:   "next",
	Short: "Calculate the next semantic version",
	Long:  "Calculate the next semantic version based on Git tags and conventional commits.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		version, err := versioning.Next(cmd.Context())
		if err != nil {
			return err
		}

		_, err = fmt.Fprintln(cmd.OutOrStdout(), tagPrefix+version.String())
		return err
	},
}

func init() {
	rootCmd.AddCommand(nextCmd)
}
