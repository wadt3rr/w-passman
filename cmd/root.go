/*
Copyright © 2026 W-PASSMAN <s0medieyoun9@gmail.com>
*/
package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/wadt3rr/w-passman/internal/storage"
	"golang.org/x/term"
)

var showPassword bool

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "w-passman",
	Short: "A simple password manager",
	Long:  `A simple password manager that allows you to manage your own password manager.`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	Run: runInteractive,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.w-passman.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.PersistentFlags().BoolVarP(&showPassword, "show", "s", false, "Show password")
}

func runInteractive(cmd *cobra.Command, args []string) {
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
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("w-pass> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading cmd: %v\n", err)
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		command := parts[0]
		_ = parts[1:]

		switch command {
		case "help":
			fmt.Println("Available commands:")
			fmt.Println("help - show help")
			fmt.Println("list - show list of entries")
		case "list":
			if len(vault.Entries) == 0 {
				fmt.Printf("No entries in vault\n")
				break
			}

			fmt.Printf("Found %d entries in vault\n", len(vault.Entries))
			if showPassword {
				fmt.Printf("%-4s %-16s %-14s %-25s %s\n", "#", "Name", "Username", "Password", "Notes")
				fmt.Printf("%-4s %-16s %-14s %-25s %s\n", "--", "---------------", "-------------", "-------------------------", "-------------------------")

				for i, entry := range vault.Entries {
					fmt.Printf("%-4d %-16s %-14s %-25s %s\n", i+1, entry.Name, entry.Username, entry.Password, entry.Notes)
				}

			} else {
				fmt.Printf("%-4s %-16s %-14s %s\n", "#", "Name", "Username", "Notes")
				fmt.Printf("%-4s %-16s %-14s %s\n", "--", "---------------", "-------------", "-------------------------")

				for i, entry := range vault.Entries {
					fmt.Printf("%-4d %-16s %-14s %s\n", i+1, entry.Name, entry.Username, entry.Notes)
				}
			}

		case "exit", "quit", "q":
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Unknown command. Type 'help'")
		}
	}
}
