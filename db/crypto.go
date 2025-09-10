package db

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"

	"golang.org/x/crypto/scrypt"
)

const (
	scryptN   = 1 << 15
	scryptR   = 8
	scryptP   = 1
	keyLength = 32
)

// NOTE: for simplicity we use a fixed salt. For stronger security consider
// storing a per-DB random salt in the master table and loading it when deriving the key.
var staticSalt = []byte("pwm-static-salt-v1")

func deriveKey(master string) ([]byte, error) {
	key, err := scrypt.Key([]byte(master), staticSalt, scryptN, scryptR, scryptP, keyLength)
	if err != nil {
		return nil, err
	}
	return key, nil
}

// Encrypt plaintext with AES-GCM and return base64(nonce|ciphertext)
func Encrypt(plaintext, master string) (string, error) {
	key, err := deriveKey(master)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nil, nonce, []byte(plaintext), nil)
	out := append(nonce, ciphertext...)
	return base64.StdEncoding.EncodeToString(out), nil
}

// Decrypt base64(nonce|ciphertext) using master password
func Decrypt(ciphertextB64, master string) (string, error) {
	key, err := deriveKey(master)
	if err != nil {
		return "", err
	}
	data, err := base64.StdEncoding.DecodeString(ciphertextB64)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ns := gcm.NonceSize()
	if len(data) < ns {
		return "", fmt.Errorf("ciphertext too short")
	}
	nonce, ct := data[:ns], data[ns:]
	plain, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
