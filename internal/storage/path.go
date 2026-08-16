package storage

import (
	"os"
	"path/filepath"
)

func VaultDir() (string, error) {
	var dir string

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	dir = filepath.Join(home, ".w-passman")

	return dir, nil
}

func VaultPath() (string, error) {
	var path string

	dir, err := VaultDir()
	if err != nil {
		return "", err
	}
	path = filepath.Join(dir, "vault.wpass")
	return path, nil
}
