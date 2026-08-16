/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/wadt3rr/w-passman/internal/crypto"
	"github.com/wadt3rr/w-passman/internal/model"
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

		salt, err := crypto.GenerateSalt()
		if err != nil {
			fmt.Println("Failed to generate salt:", err)
			return
		}
		key := crypto.DeriveKey(pass1str, salt)
		vaultData, err := json.Marshal(model.VaultData{Entries: []model.Entry{}})
		if err != nil {
			fmt.Println("Failed to marshal vault data:", err)
			return
		}
		encrypted, nonce, err := crypto.Encrypt(vaultData, key)
		if err != nil {
			fmt.Println("Failed to encrypt vault data:", err)
			return
		}
		vaultFile := model.VaultFile{
			Version: 1,
			Salt:    salt,
			Nonce:   nonce,
			Data:    encrypted,
		}
		data, err := json.Marshal(vaultFile)
		if err != nil {
			fmt.Println("Failed to marshal vault file:", err)
			return
		}

		err = os.WriteFile(vault, data, 0600)
		if err != nil {
			fmt.Println("Failed to write vault file:", err)
			return
		}

		fmt.Println("Vault file successfully initialized at:", vault)
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
