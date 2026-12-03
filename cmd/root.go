package cmd

import (
	"os"

	"carbonara-backend/version"
	"github.com/spf13/cobra"
)

var root = &cobra.Command{
	Use:   "carbonara-backend",
	Short: "Carbonara Backend Service CLI",
}

func init() {
	// Set default application timezone to Asia/Jakarta
	_ = os.Setenv("TZ", "Asia/Jakarta")

	// Attach build version metadata
	root.Version = version.Version
	root.SetVersionTemplate(version.String())

	// Register available subcommands
	root.AddCommand(serve)
}

// Execute runs the root CLI command.
func Execute() error {
	return root.Execute()
}
