package core

import (
	"encoding/json"
	"errors"
	"github.com/kiry163/pwm/internal/crypto"
	"github.com/kiry163/pwm/internal/model"
	"github.com/kiry163/pwm/internal/storage"
)

var (
	ErrIncorrectPassword = errors.New("incorrect password or corrupted data")
)

type Service struct {
	FilePath string
}

func NewService(filePath string) *Service {
	return &Service{FilePath: filePath}
}

// VaultExists checks if the vault file exists.
func (s *Service) VaultExists() bool {
	return storage.FileExists(s.FilePath)
}

// InitializeVault creates a new vault with an empty list of entries, encrypted by the password.
func (s *Service) InitializeVault(password string) error {
	salt, err := crypto.GenerateRandomBytes(32)
	if err != nil {
		return err
	}

	entries := []model.Entry{} // Empty list
	return s.save(password, salt, entries)
}

// UnlockVault reads the vault, decrypts it using the password, and returns the entries.
func (s *Service) UnlockVault(password string) ([]model.Entry, []byte, error) {
	vault, err := storage.LoadVault(s.FilePath)
	if err != nil {
		return nil, nil, err
	}

	key := crypto.DeriveKey([]byte(password), vault.Salt)
	plaintext, err := crypto.Decrypt(key, vault.Data)
	if err != nil {
		// Decryption failed (likely wrong password)
		return nil, nil, ErrIncorrectPassword
	}

	var entries []model.Entry
	if err := json.Unmarshal(plaintext, &entries); err != nil {
		return nil, nil, err
	}

	return entries, vault.Salt, nil
}

// SaveEntries encrypts the entries and saves them to the vault.
// We reuse the existing salt.
func (s *Service) SaveEntries(password string, salt []byte, entries []model.Entry) error {
	return s.save(password, salt, entries)
}

func (s *Service) save(password string, salt []byte, entries []model.Entry) error {
	jsonData, err := json.Marshal(entries)
	if err != nil {
		return err
	}

	key := crypto.DeriveKey([]byte(password), salt)
	encryptedData, err := crypto.Encrypt(key, jsonData)
	if err != nil {
		return err
	}

	vault := &storage.Vault{
		Salt: salt,
		Data: encryptedData,
	}

	return storage.SaveVault(s.FilePath, vault)
}
