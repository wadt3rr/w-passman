/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/wadt3rr/w-passman/internal/clipboard"
	"github.com/wadt3rr/w-passman/internal/model"
	"github.com/wadt3rr/w-passman/internal/storage"
	"golang.org/x/term"
)

var showPassword bool

// getCmd represents the get command
var getCmd = &cobra.Command{
	Use:   "get",
	Short: "Get an entry from the vault",
	Long: `Get an entry by name. Password is copied to clipboard by default. 
Use -s/--show to display it on screen.`,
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
			fmt.Print("Enter entry(service) name: ")
			name, err = reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Error reading entry name: %v\n", err)
				return
			}
		}
		name = strings.TrimSpace(name)

		var found *model.Entry
		for i := range vault.Entries {
			if vault.Entries[i].Name == name {
				found = &vault.Entries[i]
				break
			}
		}
		if found == nil {
			fmt.Println("Entry not found, would you like to add it? (y/n): ")

			answer, err := reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Error reading answer: %v\n", err)
				return
			}

			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer == "y" {
				fmt.Printf("Use: w-passman add\n")
				return
			} else if answer == "n" {
				fmt.Println("Okay bye!")
				return
			} else {
				fmt.Println("Invalid answer")
				return
			}
			return
		}

		if found.Notes == "" {
			fmt.Printf("Your entry: %s | %s\n", found.Name, found.Username)
		} else {
			fmt.Printf("Your entry: %s | %s | %s\n", found.Name, found.Username, found.Notes)
		}
		err = clipboard.Copy(found.Password)
		if err != nil {
			fmt.Printf("Error copying password: %v\n", err)
		} else {
			fmt.Println("Password copied to clipboard")
		}

		if showPassword {
			fmt.Printf("Password: %s\n", found.Password)
			return
		}
		fmt.Printf("Do u want me to show password? (y/n): ")

		answer, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading answer: %v\n", err)
			return
		}

		answer = strings.TrimSpace(strings.ToLower(answer))
		if answer == "y" {
			fmt.Printf("Entry password: %s\n", found.Password)
		} else if answer == "n" {
			fmt.Println("Okay bye!")
			return
		} else {
			fmt.Println("Invalid answer")
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
	getCmd.Flags().BoolVarP(&showPassword, "show", "s", false, "Show password")
}
