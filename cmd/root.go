package cmd

import (
	"os"

	emlappvibev1 "github.com/ondrejsikavibe/eml-app-vibe-v1/pkg/cmd"
	mailtovibev1 "github.com/ondrejsikavibe/mail-to-vibe-v1/pkg/cmd"
	sikalabsproxmoxoverviewv0 "github.com/sikalabsvibe/sikalabs-proxmox-overview-v0/pkg/cmd"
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
	rootCmd.AddCommand(sikalabsproxmoxoverviewv0.RootCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
