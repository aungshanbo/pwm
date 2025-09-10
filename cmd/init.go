package cmd

import (
	"fmt"

	"github.com/aungshanbo/pwm/config"
	"github.com/aungshanbo/pwm/db"
	"github.com/spf13/cobra"
)

var dbPath string
var masterPass string
var name string

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new password database",
	Run: func(cmd *cobra.Command, args []string) {
		if dbPath == "" || masterPass == "" || name == "" {
			fmt.Println("Usage: pwm init --name NAME --db FILE --password MASTER")
			return
		}

		err := db.InitDB(dbPath, masterPass)
		if err != nil {
			fmt.Println("Failed to initalize DB:", err)
			return
		}

		cfg, _ := config.LoadConfig()
		cfg.Contexts[name] = config.Context{DB: dbPath}
		if cfg.CurrentContext == "" {
			cfg.CurrentContext = name
		}
		config.SaveConfig(cfg)
		fmt.Printf("Initialized DB at %s and added context '%s'\n", dbPath, name)
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
	initCmd.Flags().StringVar(&dbPath, "db", "", "Path to database file")
	initCmd.Flags().StringVar(&name, "name", "", "Context name")
	initCmd.Flags().StringVar(&masterPass, "password", "", "Master password")
}
