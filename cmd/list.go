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
	Short: "List all entries in the vault",
	Long:  `List all entries in the vault. Use -s/--show to also display passwords.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Print("Type master password: ")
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
		if showPassword {
			fmt.Printf("%-4s %-16s %-14s %-25s %s\n", "#", "Name", "Username", "Password", "Notes")
			fmt.Printf("%-4s %-16s %-14s %-25s %s\n", "--", "---------------", "-------------", "-------------------------", "-------------------------")

			for i, entry := range vault.Entries {
				fmt.Printf("%-4d %-16s %-14s %-25s %s\n", i+1, entry.Name, entry.Username, entry.Password, entry.Notes)
			}
			return
		}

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
