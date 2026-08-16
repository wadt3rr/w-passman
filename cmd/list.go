/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/wadt3rr/w-passman/internal/storage"
	"golang.org/x/term"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		const (
			lenNumColumn      int = 3
			lenNameColumn     int = 12
			lenUsernameColumn int = 12
			lenNotesColumn    int = 30
		)

		fmt.Println("Type master password: ")
		password, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			fmt.Printf("Error reading password: %v\n", err)
			return
		}
		fmt.Println()
		vault, err := storage.Load(password)
		if err != nil {
			fmt.Printf("Error loading vault: %v\n", err)
			return
		}
		if len(vault.Entries) == 0 {
			fmt.Printf("No entries in vault\n")
			return
		}

		fmt.Printf("Found %d entries in vault\n", len(vault.Entries))

		fmt.Printf("%-4s %-16s %-14s %s\n", "#", "Name", "Username", "Notes")
		fmt.Printf("%-4s %-16s %-14s %s\n", "--", "---------------", "-------------", "-------------------------")

		for i, entry := range vault.Entries {
			fmt.Printf("%-4d %-16s %-14s %s\n", i+1, entry.Name, entry.Username, entry.Notes)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
