package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/xandr0x/veru/internal/versioning"
)

var currentCmd = &cobra.Command{
	Use:   "current",
	Short: "Display the current semantic version",
	Long:  "Display the current semantic version based on Git tags.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		version, err := versioning.Current(cmd.Context())
		if err != nil {
			return err
		}

		_, err = fmt.Fprintln(cmd.OutOrStdout(), tagPrefix+version.String())
		return err
	},
}

func init() {
	rootCmd.AddCommand(currentCmd)
}
