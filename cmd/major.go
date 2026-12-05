package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xandr0x/veru/internal/versioning"
)

var majorCmd = &cobra.Command{
	Use:   "major",
	Short: "Display the next major version",
	Long:  "Display the next semantic version with the major version incremented.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		version, err := versioning.Major(cmd.Context())
		if err != nil {
			return err
		}

		_, err = fmt.Fprintln(cmd.OutOrStdout(), tagPrefix+version.String())
		return err
	},
}

func init() {
	rootCmd.AddCommand(majorCmd)
}
