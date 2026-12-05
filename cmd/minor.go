package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xandr0x/veru/internal/versioning"
)

var minorCmd = &cobra.Command{
	Use:   "minor",
	Short: "Display the next minor version",
	Long:  "Display the next semantic version with the minor version incremented.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		version, err := versioning.Minor(cmd.Context())
		if err != nil {
			return err
		}

		_, err = fmt.Fprintln(cmd.OutOrStdout(), tagPrefix+version.String())
		return err
	},
}

func init() {
	rootCmd.AddCommand(minorCmd)
}
