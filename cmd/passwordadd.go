package cmd

import (
	"fmt"
	"syscall"

	"github.com/aungshanbo/pwm/config"
	"github.com/aungshanbo/pwm/db"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var (
	addServiceName string
	username       string
	password       string
)

var PassaddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add new username & password",
	Run: func(cmd *cobra.Command, args []string) {
		dbFile, err := config.GetCurrentDB()
		if err != nil {
			fmt.Println("Failed to get current DB:", err)
		}
		fmt.Print("Master Password: ")
		bytePassword, err := term.ReadPassword(int(syscall.Stdin))
		if err != nil {
			fmt.Println("Faild to read password", err)
			return
		}

		masterPassword := string(bytePassword)

		database, err := db.GetDB(dbFile, masterPassword)
		if err != nil {
			fmt.Println("Failed to open DB:", err)
			return
		}
		defer database.Close()

		if err := db.SavePassword(database, addServiceName, username, password, masterPassword); err != nil {
			fmt.Println("Failed to save password:", err)
			return
		}
		fmt.Println("Password saved successfully!")
	},
}

func init() {
	rootCmd.AddCommand(PassaddCmd)

	PassaddCmd.Flags().StringVar(&addServiceName, "service", "", "Service name")
	PassaddCmd.Flags().StringVar(&username, "username", "", "Username")
	PassaddCmd.Flags().StringVar(&password, "password", "", "Password")
	PassaddCmd.MarkFlagRequired("service")
	PassaddCmd.MarkFlagRequired("username")
	PassaddCmd.MarkFlagRequired("password")
}
