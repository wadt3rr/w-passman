/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/wadt3rr/w-passman/internal/model"
	"github.com/wadt3rr/w-passman/internal/storage"
	"golang.org/x/term"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete an entry from the vault",
	Long:  `Delete an entry from the vault by name. If multiple entries have the same name, you will be asked for username. The oldest entry (by UpdatedAt) will be deleted if still ambiguous.`,
	Run: func(cmd *cobra.Command, args []string) {
		reader := bufio.NewReader(os.Stdin)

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

		var name string
		if len(args) > 0 {
			name = args[0]
		} else {
			fmt.Print("Enter entry name: ")
			name, err = reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Error reading name: %v\n", err)
				return
			}
		}
		name = strings.TrimSpace(name)
		if name == "" {
			fmt.Println("Name cannot be empty")
			return
		}

		var found []model.Entry
		for _, entry := range vault.Entries {
			if entry.Name == name {
				found = append(found, entry)
			}
		}

		if len(found) == 0 {
			fmt.Println("No entries found to delete")
			return
		}

		var toDelete model.Entry

		if len(found) == 1 {
			toDelete = found[0]
		} else {
			fmt.Printf("\nFound %d entries with name %q:\n\n", len(found), name)
			fmt.Printf("%-4s %-16s %-14s %s\n", "#", "Username", "UpdatedAt", "Notes")
			fmt.Printf("%-4s %-16s %-14s %s\n", "--", "---------------", "-------------", "-------------------------")

			for i, entry := range found {
				fmt.Printf("%-4d %-16s %-14s %s\n",
					i+1,
					entry.Username,
					entry.UpdatedAt.Format(time.RFC822),
					entry.Notes,
				)
			}

			fmt.Print("\nType username to select entry: ")
			username, err := reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Error reading username: %v\n", err)
				return
			}
			username = strings.TrimSpace(username)

			var filtered []model.Entry
			for _, entry := range found {
				if entry.Username == username {
					filtered = append(filtered, entry)
				}
			}

			if len(filtered) == 0 {
				fmt.Println("No entries found with this username")
				return
			}

			toDelete = filtered[0]
			for _, entry := range filtered[1:] {
				if entry.UpdatedAt.Before(toDelete.UpdatedAt) {
					toDelete = entry
				}
			}
		}

		fmt.Printf("\nYou are about to delete:\n")
		fmt.Printf("  Name:     %s\n", toDelete.Name)
		fmt.Printf("  Username: %s\n", toDelete.Username)
		fmt.Printf("  Notes:    %s\n", toDelete.Notes)
		fmt.Printf("  Updated:  %s\n\n", toDelete.UpdatedAt.Format(time.RFC822))

		fmt.Print("Confirm deletion (y/n): ")
		confirm, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading confirmation: %v\n", err)
			return
		}
		confirm = strings.ToLower(strings.TrimSpace(confirm))

		if confirm != "y" {
			fmt.Println("Aborted")
			return
		}

		// Удаляем
		newEntries := deleteEntry(vault.Entries, toDelete)
		vault.Entries = newEntries

		if err := storage.Save(password, vault); err != nil {
			fmt.Printf("Error saving vault: %v\n", err)
			return
		}

		fmt.Printf("Successfully deleted entry %q\n", toDelete.Name)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}

func deleteEntry(entries []model.Entry, entry model.Entry) []model.Entry {
	newEntries := make([]model.Entry, 0, len(entries)-1)
	for _, e := range entries {
		if e.ID != entry.ID {
			newEntries = append(newEntries, e)
		}
	}
	return newEntries
}
