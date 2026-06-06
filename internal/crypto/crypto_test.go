package crypto

import (
	"bytes"
	"testing"
)

func TestCryptoFlow(t *testing.T) {
	password := []byte("my_secret_password")
	plaintext := []byte("This is a secret message that needs to be encrypted.")

	// 1. Generate Salt
	salt, err := GenerateRandomBytes(saltSize)
	if err != nil {
		t.Fatalf("Failed to generate salt: %v", err)
	}

	// 2. Derive Key
	key := DeriveKey(password, salt)
	if len(key) != 32 {
		t.Errorf("Expected key length 32, got %d", len(key))
	}

	// 3. Encrypt
	encryptedData, err := Encrypt(key, plaintext)
	if err != nil {
		t.Fatalf("Failed to encrypt: %v", err)
	}

	// 4. Decrypt
	decryptedPlaintext, err := Decrypt(key, encryptedData)
	if err != nil {
		t.Fatalf("Failed to decrypt: %v", err)
	}

	// 5. Verify
	if !bytes.Equal(plaintext, decryptedPlaintext) {
		t.Errorf("Decrypted text does not match original.\nOriginal: %s\nDecrypted: %s", plaintext, decryptedPlaintext)
	}
}

func TestDecryptWithWrongKey(t *testing.T) {
	password := []byte("correct_password")
	wrongPassword := []byte("wrong_password")
	plaintext := []byte("secret")

	salt, _ := GenerateRandomBytes(saltSize)
	key := DeriveKey(password, salt)
	wrongKey := DeriveKey(wrongPassword, salt)

	encryptedData, _ := Encrypt(key, plaintext)

	_, err := Decrypt(wrongKey, encryptedData)
	if err == nil {
		t.Error("Expected decryption to fail with wrong key, but it succeeded")
	}
}
