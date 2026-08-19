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

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"github.com/wadt3rr/w-passman/internal/clipboard"
	"github.com/wadt3rr/w-passman/internal/crypto"
	"github.com/wadt3rr/w-passman/internal/model"
	"github.com/wadt3rr/w-passman/internal/storage"
	"golang.org/x/term"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new entry",
	Long:  `Add a new entry to the vault`,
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

		fmt.Print("Type name of the entry(service) (required): ")
		name, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading name: %v\n", err)
			return
		}
		name = strings.TrimSpace(name)
		if name == "" {
			fmt.Println("Name is empty")
			return
		}

		fmt.Print("Type username (required): ")
		username, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading username: %v\n", err)
			return
		}
		username = strings.TrimSpace(username)
		if username == "" {
			fmt.Println("Username is empty")
			return
		}

		fmt.Print("Type password or type 'gen' to generate rand password: ")
		pass, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			fmt.Printf("Error reading password: %v\n", err)
			return
		}
		fmt.Println()

		if strings.TrimSpace(strings.ToLower(string(pass))) == "gen" {
			fmt.Print("Enter password 8 <= length <= 64: ")
			lengthStr, err := reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Error reading password length: %v\n", err)
				return
			}
			lengthStr = strings.TrimSpace(lengthStr)

			length, err := strconv.Atoi(lengthStr)
			if err != nil || length < 8 || length > 64 {
				fmt.Println("Password length is not valid (must be between 8 and 64))")
				return
			}

			pass, err = crypto.GeneratePassword(length)
			if err != nil {
				fmt.Printf("Error generating password: %v\n", err)
				return
			}
			fmt.Printf("Generated password: %s\n", pass)
			err = clipboard.Copy(string(pass))
			if err != nil {
				fmt.Printf("Error copying password: %v\n", err)
			} else {
				fmt.Printf("Password copied to clipboard\n")
			}
		}

		fmt.Print("Type additional notes (not required, press Enter to skip): ")
		notes, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading notes: %v\n", err)
			return
		}
		notes = strings.TrimSpace(notes)

		id, err := uuid.NewV7()
		if err != nil {
			fmt.Printf("Error generating id: %v\n", err)
			return
		}
		entry := model.Entry{
			ID:        id.String(),
			Name:      name,
			Username:  username,
			Password:  string(pass),
			Notes:     notes,
			Tags:      []string{},
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}

		vault.Entries = append(vault.Entries, entry)
		err = storage.Save(password, vault)
		if err != nil {
			fmt.Printf("Error saving vault: %v\n", err)
			return
		}
		fmt.Println("Added entry")

	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
