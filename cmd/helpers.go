package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/kiry163/pwm/internal/core"
	"golang.org/x/term"
)

func defaultVaultPath(home string) string {
	return filepath.Join(home, ".config", "pwm", "pwm.dat")
}

func defaultConfigPath(home string) string {
	return filepath.Join(home, ".config", "pwm", "config.toml")
}

func defaultSyncStatePath(home string) string {
	return filepath.Join(home, ".config", "pwm", "sync-state.json")
}

func newDefaultService() (*core.Service, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return core.NewService(defaultVaultPath(home)), nil
}

func readMasterPassword() (string, error) {
	fmt.Print("Enter Master Password: ")
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return "", err
	}
	return string(bytePassword), nil
}
