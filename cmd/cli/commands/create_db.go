package commands

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	"github.com/spf13/cobra"
)

// createDBCmd is a subcommand to create a database
var createDBCmd = &cobra.Command{
	Use:   "db",
	Short: "Creates database with a given name.",
	Long:  "Creates database with a given name, using a template to set encoding and collation configuration.",
	Run:   createDB,
}

func createDB(cobraCmd *cobra.Command, args []string) {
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

	createAppDBSQL := fmt.Sprintf(
		`CREATE DATABASE %s
		WITH
		  TEMPLATE template0
		  ENCODING 'UTF8'
		  LC_COLLATE 'C'
		  LC_CTYPE 'C';`,
		pqQuoteIdentifier(dbName),
	)

	_, err = db.Exec(createAppDBSQL)
	if err != nil {
		log.Fatal("Error creating application database:", err)
	}
	fmt.Printf("Database %s created successfully.\n", dbName)
}

func init() {
	createCmd.AddCommand(createDBCmd)
}

// pqQuoteIdentifier safely quotes database identifiers (like db names)
func pqQuoteIdentifier(identifier string) string {
	return `"` + identifier + `"`
}
