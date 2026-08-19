/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/wadt3rr/w-passman/internal/clipboard"
	"github.com/wadt3rr/w-passman/internal/crypto"
	"github.com/wadt3rr/w-passman/internal/model"
	"github.com/wadt3rr/w-passman/internal/storage"
	"golang.org/x/term"
)

// editCmd represents the edit command
var editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit an existing entry",
	Long:  `Edit an existing entry in the vault. Press Enter to keep the current value of a field.`,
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
			fmt.Println("No entries found to edit")
			return
		}

		var toEdit model.Entry

		if len(found) == 1 {
			toEdit = found[0]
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

			toEdit = filtered[0]
			for _, entry := range filtered[1:] {
				if entry.UpdatedAt.Before(toEdit.UpdatedAt) {
					toEdit = entry
				}
			}
		}

		fmt.Printf("\nYou are about to edit:\n")
		fmt.Printf("  Name:     %s\n", toEdit.Name)
		fmt.Printf("  Username: %s\n", toEdit.Username)
		fmt.Printf("  Notes:    %s\n", toEdit.Notes)
		fmt.Printf("  Updated:  %s\n\n", toEdit.UpdatedAt.Format(time.RFC822))

		fmt.Print("Confirm editing (y/n): ")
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

		fmt.Printf("Enter new name or press enter to continue: ")
		newName, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading name: %v\n", err)
		}
		newName = strings.TrimSpace(newName)
		if newName != "" {
			toEdit.Name = newName
		}

		fmt.Printf("Enter new username or press enter to continue: ")
		newUsername, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading username: %v\n", err)
		}
		newUsername = strings.TrimSpace(newUsername)
		if newUsername != "" {
			toEdit.Username = newUsername
		}

		fmt.Printf("Enter new notes or press enter to continue: ")
		newNotes, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading notes: %v\n", err)
		}
		newNotes = strings.TrimSpace(newNotes)
		if newNotes != "" {
			toEdit.Notes = newNotes
		}

		fmt.Printf("Enter new password, or type 'gen' to generate new password, or press enter to continue: ")
		newPass, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			fmt.Printf("Error reading password: %v\n", err)
			return
		}
		fmt.Println()
		if string(newPass) != "" && string(newPass) != "gen" {
			toEdit.Password = string(newPass)
		}

		if strings.TrimSpace(strings.ToLower(string(newPass))) == "gen" {
			fmt.Print("Enter password 8 <= length <= 64: ")
			lengthStr, err := reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Error reading password length: %v\n", err)
				return
			}
			lengthStr = strings.TrimSpace(lengthStr)

			length, err := strconv.Atoi(lengthStr)
			if err != nil || length < 8 || length > 64 {
				fmt.Println("Password length is not valid (must be between 8 and 64)")
				return
			}

			newPass, err = crypto.GeneratePassword(length)
			if err != nil {
				fmt.Printf("Error generating password: %v\n", err)
				return
			}
			toEdit.Password = string(newPass)
			fmt.Printf("Generated password: %s\n", newPass)
			err = clipboard.Copy(string(newPass))
			if err != nil {
				fmt.Printf("Error copying password: %v\n", err)
			} else {
				fmt.Printf("Password copied to clipboard\n")
			}
		}

		toEdit.UpdatedAt = time.Now().UTC()

		for i := range vault.Entries {
			if vault.Entries[i].ID == toEdit.ID {
				vault.Entries[i] = toEdit
				break
			}
		}

		if err := storage.Save(password, vault); err != nil {
			fmt.Printf("Error saving vault: %v\n", err)
			return
		}

		fmt.Printf("Successfully edited entry %q\n", toEdit.Name)
	},
}

func init() {
	rootCmd.AddCommand(editCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// editCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// editCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
