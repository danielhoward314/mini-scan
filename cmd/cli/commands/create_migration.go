package commands

import (
	"log"

	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	"github.com/spf13/cobra"
)

// createMigrationCmd is a subcommand to create a migration .sql file with the current timestamp
var createMigrationCmd = &cobra.Command{
	Use:   "migration",
	Short: "Creates a new migration file with a given name.",
	Long:  "Creates a new migration file with a given name. Uses a timestamp for goose bookkeeping.",
	Run:   createMigration,
}

func createMigration(cobraCmd *cobra.Command, args []string) {
	if len(args) != 1 {
		log.Fatal("must provide name for migration file")
	}
	migrationName := args[0]

	goose.SetBaseFS(embedMigrations)

	err := goose.Create(nil, embeddedPathMigrations, migrationName, "sql")
	if err != nil {
		log.Fatalf("Error creating migration file: %s", err.Error())
	}
}

func init() {
	createCmd.AddCommand(createMigrationCmd)
}
