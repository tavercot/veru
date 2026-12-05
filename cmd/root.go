package cmd

import (
	"fmt"

	"github.com/Masterminds/semver/v3"
	"github.com/spf13/cobra"
)

var tagPrefix string

var rootCmd = &cobra.Command{
	Use:          "veru",
	Short:        "Semantic versioning utility",
	Long:         "A lightweight CLI for determining semantic versions from Git tags and conventional commits.",
	SilenceUsage: true,
}

func Execute(version string) error {
	rootCmd.Version = version
	return rootCmd.Execute()
}

func printVersion(cmd *cobra.Command, version *semver.Version, err error) error {
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), tagPrefix+version.String())
	return err
}

func init() {
	rootCmd.SetVersionTemplate("{{.Version}}\n")
	rootCmd.PersistentFlags().StringVar(&tagPrefix, "tag-prefix", "v", "Prefix for semantic version output")
}
