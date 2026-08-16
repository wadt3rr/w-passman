package storage

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/wadt3rr/w-passman/internal/crypto"
	"github.com/wadt3rr/w-passman/internal/model"
)

func Load(masterPassword string) (*model.VaultData, error) {
	path, err := VaultPath()
	if err != nil {
		return nil, fmt.Errorf("error getting path to vault: %v", err)
	}
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error reading file: %v", err)
	}
	var vaultFile model.VaultFile
	err = json.Unmarshal(file, &vaultFile)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling file: %v", err)
	}
	key := crypto.DeriveKey(masterPassword, vaultFile.Salt)
	data, err := crypto.Decrypt(vaultFile.Data, vaultFile.Nonce, key)
	if err != nil {
		return nil, fmt.Errorf("error decrypting data: %v", err)
	}
	var vaultData model.VaultData
	err = json.Unmarshal(data, &vaultData)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling data: %v", err)
	}
	return &vaultData, nil

}

func Save(masterPassword string, vaultData *model.VaultData) error {
	path, err := VaultPath()
	if err != nil {
		return fmt.Errorf("error getting path to vault: %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("error reading file: %v", err)
	}

	var vaultFile model.VaultFile
	err = json.Unmarshal(content, &vaultFile)
	if err != nil {
		return fmt.Errorf("error unmarshalling file: %v", err)
	}

	key := crypto.DeriveKey(masterPassword, vaultFile.Salt)

	jsonData, err := json.Marshal(vaultData)
	if err != nil {
		return fmt.Errorf("error marshalling data: %v", err)
	}

	ciphertext, nonce, err := crypto.Encrypt(jsonData, key)
	if err != nil {
		return fmt.Errorf("error encrypting data: %v", err)
	}

	newVaultFile := model.VaultFile{
		Version: 1,
		Salt:    vaultFile.Salt,
		Nonce:   nonce,
		Data:    ciphertext,
	}

	data, err := json.Marshal(newVaultFile)
	if err != nil {
		return fmt.Errorf("error marshalling vault file: %v", err)
	}

	err = os.WriteFile(path, data, 0600)
	if err != nil {
		return fmt.Errorf("error writing file: %v", err)
	}

	return nil
}
