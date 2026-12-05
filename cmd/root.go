package cmd

import "github.com/spf13/cobra"

var tagPrefix string

var rootCmd = &cobra.Command{
	Use:          "veru",
	Short:        "Semantic versioning utility",
	Long:         "A lightweight CLI for determining semantic versions from Git tags and conventional commits.",
	SilenceUsage: true,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&tagPrefix, "tag-prefix", "v", "Prefix for semantic version output")
}
