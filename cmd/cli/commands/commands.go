package commands

import (
	"log"
	"os"

	"github.com/danielhoward314/mini-scan/config"
	"github.com/spf13/cobra"
)

var (
	cfg *config.ConfigCLI
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "mini-scan-cli",
	Short: "A CLI for managing the database and its schema.",
	Long:  "A CLI for managing the database and its schema. Uses github.com/pressly/goose.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		cfg, err = config.GetConfigCLI()
		if err != nil {
			log.Fatalf("failed to load config: %v", err)
		}
		return nil
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
