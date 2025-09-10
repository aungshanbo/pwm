package cmd

import (
	"fmt"

	"github.com/aungshanbo/pwm/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage pwm configuration",
}

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new context",
	Run: func(cmd *cobra.Command, args []string) {
		if name == "" || dbPath == "" {
			fmt.Println("Usage: pwm config add --name NAME --db PATH")
			return
		}

		cfg, _ := config.LoadConfig()
		cfg.Contexts[name] = config.Context{DB: dbPath}
		if cfg.CurrentContext == "" {
			cfg.CurrentContext = name
		}
		config.SaveConfig(cfg)
		fmt.Printf("Added context '%s' with db %s\n", name, dbPath)
	},
}

var useCmd = &cobra.Command{
	Use:   "use",
	Short: "Switch current context",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 1 {
			fmt.Println("Usage: pwm config use NAME")
			return
		}
		name := args[0]

		cfg, _ := config.LoadConfig()
		if _, ok := cfg.Contexts[name]; !ok {
			fmt.Printf("Context '%s' not found\n", name)
			return
		}
		cfg.CurrentContext = name
		config.SaveConfig(cfg)
		fmt.Println("Switched to context:", name)
	},
}

var viewCmd = &cobra.Command{
	Use:   "view",
	Short: "View Current Config",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, _ := config.LoadConfig()
		fmt.Printf("Current context: %s\n", cfg.CurrentContext)
		for k, v := range cfg.Contexts {
			marker := ""
			if k == cfg.CurrentContext {
				marker = "*"
			}
			fmt.Printf("%s %s => %s\n", marker, k, v.DB)
		}
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(addCmd, useCmd, viewCmd)
	addCmd.Flags().StringVar(&name, "name", "", "Context name")
	addCmd.Flags().StringVar(&dbPath, "db", "", "Database file path")
}
