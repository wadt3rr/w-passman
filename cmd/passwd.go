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

// passwdCmd represents the passwd command
var passwdCmd = &cobra.Command{
	Use:   "passwd",
	Short: "Change the master password",
	Long:  `Change the master password of the vault. The vault will be re-encrypted with a new salt and key.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Print("Type current master password: ")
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

		fmt.Print("Type new master password: ")
		newPass1, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			fmt.Printf("Error reading password: %v\n", err)
			return
		}
		fmt.Println()

		fmt.Print("Confirm new master password: ")
		newPass2, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			fmt.Printf("Error reading password: %v\n", err)
			return
		}
		fmt.Println()

		if string(newPass1) != string(newPass2) {
			fmt.Println("Passwords do not match")
			return
		}

		salt, err := crypto.GenerateSalt()
		if err != nil {
			fmt.Printf("Error generating salt: %v\n", err)
			return
		}

		key := crypto.DeriveKey(newPass1, salt)

		plaintext, err := json.Marshal(vault)
		if err != nil {
			fmt.Printf("Error marshalling vault: %v\n", err)
			return
		}

		ciphertext, nonce, err := crypto.Encrypt(plaintext, key)
		if err != nil {
			fmt.Printf("Error encrypting vault: %v\n", err)
			return
		}

		newVaultFile := model.VaultFile{
			Version: 1,
			Salt:    salt,
			Nonce:   nonce,
			Data:    ciphertext,
		}

		path, err := storage.VaultPath()
		if err != nil {
			fmt.Printf("Error getting vault path: %v\n", err)
			return
		}

		fileData, err := json.Marshal(newVaultFile)
		if err != nil {
			fmt.Printf("Error marshalling new vault file: %v\n", err)
			return
		}

		if err := os.WriteFile(path, fileData, 0600); err != nil {
			fmt.Printf("Error writing vault file: %v\n", err)
			return
		}

		fmt.Println("Master password successfully changed")
	},
}

func init() {
	rootCmd.AddCommand(passwdCmd)
}
