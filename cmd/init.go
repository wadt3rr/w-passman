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

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new vault",
	Long: `Checks if a vault is initialized. 
If the vault is already initialized, asks user if he want to rewrite it
Asks user to write a new master-password (two times) and create a new encrypted vault-file.`,
	Run: func(cmd *cobra.Command, args []string) {
		vault, err := storage.VaultPath()
		if err != nil {
			fmt.Println("Failed to get vault path:", err)
			return
		}

		if _, err = os.Stat(vault); err == nil {
			fmt.Println("Vault already initialized")
			return
		} else if !os.IsNotExist(err) {
			fmt.Println("Failed to check vault:", err)
			return
		}

		dir, err := storage.VaultDir()
		if err != nil {
			fmt.Println("Failed to get vault dir:", err)
			return
		}

		if err := os.MkdirAll(dir, 0700); err != nil {
			fmt.Println("Failed to create vault dir:", err)
			return
		}

		fmt.Print("Enter master password: ")
		pass1, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			fmt.Println("Failed to read password:", err)
			return
		}
		pass1str := string(pass1)
		fmt.Println()

		fmt.Print("Confirm master password: ")
		pass2, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			fmt.Println("Failed to read password:", err)
			return
		}
		fmt.Println()
		if pass1str != string(pass2) {
			fmt.Println("Passwords do not match")
			return
		}

		file, err := os.OpenFile(vault, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			fmt.Println("Failed creating vault file:", err)
			return
		}
		defer file.Close()

		fmt.Println("Vault file successfully initialized at:", vault)

	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
