package commands

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	"github.com/spf13/cobra"
)

// dropDBCmd is a subcommand to drop a database
var dropDBCmd = &cobra.Command{
	Use:   "db",
	Short: "Drops the application database.",
	Long:  "Drops the application database.",
	Run:   dropDB,
}

func dropDB(cobraCmd *cobra.Command, args []string) {
	if len(args) != 1 {
		log.Fatal("must provide name for database")
	}
	dbName := args[0]
	if cfg == nil {
		log.Fatal("missing database configuration")
	}
	db, err := sql.Open(cfg.DriverName, cfg.MainDBDataSourceName)
	if err != nil {
		log.Fatal("Error connecting to the database:", err)
	}
	defer db.Close()

	dropAppDBSQL := fmt.Sprintf("DROP DATABASE IF EXISTS %s;", pqQuoteIdentifier(dbName))
	_, err = db.Exec(dropAppDBSQL)
	if err != nil {
		log.Fatal("Error dropping application database:", err)
	}
	fmt.Printf("Database %s dropped successfully.\n", dbName)
}

func init() {
	dropCmd.AddCommand(dropDBCmd)
}
