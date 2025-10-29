package commands

import (
	"embed"

	"github.com/spf13/cobra"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

const (
	dirMigrations          = "migrations"
	embeddedPathMigrations = "./migrations"
)

// migrateCmd is a subcommand that runs or rolls back goose migrations
var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Parent command for [up|down] commands.",
	Long:  "Parent command for [up|down] commands for running or rolling back goose migrations.",
}

func init() {
	rootCmd.AddCommand(migrateCmd)
}
