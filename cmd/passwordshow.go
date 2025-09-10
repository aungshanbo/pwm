package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"

	"github.com/aungshanbo/pwm/config"
	"github.com/aungshanbo/pwm/db"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var showServiceName string

var PassshowCmd = &cobra.Command{
	Use:   "get",
	Short: "Show new username & password",
	Run: func(cmd *cobra.Command, args []string) {
		// 1) get DB path from current context
		dbFile, err := config.GetCurrentDB()
		if err != nil {
			fmt.Println("Failed to get current DB:", err)
			return
		}

		// 2) ask master password (hidden)
		fmt.Print("Master Password: ")
		mpBytes, err := term.ReadPassword(int(syscall.Stdin))
		fmt.Println()
		if err != nil {
			fmt.Println("Failed to read password:", err)
			return
		}
		masterPassword := strings.TrimSpace(string(mpBytes))

		// 3) open DB (also verifies master password)
		database, err := db.GetDB(dbFile, masterPassword)
		if err != nil {
			fmt.Println("Failed to open DB:", err)
			return
		}
		defer database.Close()

		// 4) decide which service to use
		selectedService := showServiceName
		if selectedService == "" {
			services, err := db.ListServices(database)
			if err != nil {
				fmt.Println("Failed to list services:", err)
				return
			}
			if len(services) == 0 {
				fmt.Println("No services stored.")
				return
			}
			fmt.Println("Please choose a service:")
			for i, s := range services {
				fmt.Printf("%d) %s\n", i+1, s)
			}
			fmt.Print("Enter number: ")
			reader := bufio.NewReader(os.Stdin)
			line, _ := reader.ReadString('\n')
			line = strings.TrimSpace(line)
			idx, err := strconv.Atoi(line)
			if err != nil || idx < 1 || idx > len(services) {
				fmt.Println("Invalid choice")
				return
			}
			selectedService = services[idx-1]
		}

		// 5) get entries for the selected service (decrypted)
		entries, err := db.GetPasswordsByService(database, selectedService, masterPassword)
		if err != nil {
			fmt.Println("Failed to get passwords:", err)
			return
		}
		if len(entries) == 0 {
			fmt.Println("No entries for service:", selectedService)
			return
		}

		// 6) if multiple entries, let user choose
		chosen := 0
		if len(entries) > 1 {
			fmt.Printf("Found %d entries for %s\n", len(entries), selectedService)
			for i, e := range entries {
				fmt.Printf("%d) %s (id=%d)\n", i+1, e.Username, e.ID)
			}
			fmt.Print("Enter number: ")
			reader := bufio.NewReader(os.Stdin)
			line, _ := reader.ReadString('\n')
			line = strings.TrimSpace(line)
			idx, err := strconv.Atoi(line)
			if err != nil || idx < 1 || idx > len(entries) {
				fmt.Println("Invalid choice")
				return
			}
			chosen = idx - 1
		}

		// 7) show selected entry (if only one, chosen == 0)
		e := entries[chosen]
		fmt.Printf("Service: %s\nUsername: %s\nPassword: %s\n", e.Service, e.Username, e.Password)
	},
}

func init() {
	rootCmd.AddCommand(PassshowCmd)
	PassshowCmd.Flags().StringVar(&showServiceName, "service", "", "Service name (optional)")
}
