package cmd

import (
	"os"

	emlappvibev1 "github.com/ondrejsikavibe/eml-app-vibe-v1/pkg/cmd"
	mailtovibev1 "github.com/ondrejsikavibe/mail-to-vibe-v1/pkg/cmd"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:          "osv",
	Short:        "Ondrej Sika's vibecoded apps in one binary",
	SilenceUsage: true,
}

func init() {
	rootCmd.AddCommand(emlappvibev1.RootCmd)
	rootCmd.AddCommand(mailtovibev1.RootCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
