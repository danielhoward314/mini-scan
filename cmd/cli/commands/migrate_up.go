package commands

import (
	"database/sql"
	"log"

	"github.com/pressly/goose/v3"
	"github.com/spf13/cobra"
)

// migrateUpCmd is a subcommand that runs goose migrations
var migrateUpCmd = &cobra.Command{
	Use:   "up",
	Short: "Runs the sql migrations.",
	Long:  "Runs the sql migrations, using goose to run only new migrations.",
	Run:   migrateUp,
}

func migrateUp(cobraCmd *cobra.Command, args []string) {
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

	err = goose.Up(db, dirMigrations)
	if err != nil {
		panic(err)
	}
}

func init() {
	migrateCmd.AddCommand(migrateUpCmd)
}
