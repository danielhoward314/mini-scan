package commands

import (
	"database/sql"
	"log"

	"github.com/pressly/goose/v3"
	"github.com/spf13/cobra"
)

// migrateDownCmd is a subcommand that rolls back goose migrations
var migrateDownCmd = &cobra.Command{
	Use:   "down",
	Short: "Rolls back a sql migration.",
	Long:  "Rolls back a sql migration, using goose bookkeeping to do so in reverse chronological order of migrations.",
	Run:   migrateDown,
}

func migrateDown(cobraCmd *cobra.Command, args []string) {
	goose.SetBaseFS(embedMigrations)
	if cfg == nil {
		log.Fatal("missing database configuration")
	}
	db, err := sql.Open(cfg.DriverName, cfg.AppDBDataSourceName)
	if err != nil {
		log.Fatal("Error connecting to the database:", err)
	}
	defer db.Close()

	err = goose.SetDialect(cfg.DriverName)
	if err != nil {
		panic(err)
	}

	err = goose.Down(db, dirMigrations)
	if err != nil {
		panic(err)
	}
}

func init() {
	migrateCmd.AddCommand(migrateDownCmd)
}
