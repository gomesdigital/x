package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"os"

	"golang.org/x/crypto/pbkdf2"
)

const (
	saltSize   = 16
	keySize    = 32
	iterations = 100000
)

// Encryptor handles encryption and decryption of data
type Encryptor struct {
	password []byte
}

// NewEncryptor creates a new encryptor with the given password
func NewEncryptor(password string) *Encryptor {
	return &Encryptor{
		password: []byte(password),
	}
}

// deriveKey derives an AES key from the password using PBKDF2
func (e *Encryptor) deriveKey(salt []byte) []byte {
	return pbkdf2.Key(e.password, salt, iterations, keySize, sha256.New)
}

// Encrypt encrypts plaintext data and returns base64 encoded ciphertext
func (e *Encryptor) Encrypt(plaintext []byte) (string, error) {
	// Generate random salt
	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", err
	}

	// Derive key from password and salt
	key := e.deriveKey(salt)

	// Create cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// Generate nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// Encrypt data
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)

	// Prepend salt to ciphertext
	result := append(salt, ciphertext...)

	return base64.StdEncoding.EncodeToString(result), nil
}

// Decrypt decrypts base64 encoded ciphertext and returns plaintext
func (e *Encryptor) Decrypt(encodedCiphertext string) ([]byte, error) {
	// Decode base64
	data, err := base64.StdEncoding.DecodeString(encodedCiphertext)
	if err != nil {
		return nil, err
	}

	if len(data) < saltSize {
		return nil, errors.New("ciphertext too short")
	}

	// Extract salt
	salt := data[:saltSize]
	ciphertext := data[saltSize:]

	// Derive key from password and salt
	key := e.deriveKey(salt)

	// Create cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	if len(ciphertext) < gcm.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}

	// Extract nonce and decrypt
	nonce := ciphertext[:gcm.NonceSize()]
	ciphertext = ciphertext[gcm.NonceSize():]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

// EncryptFile encrypts data and writes to file
func (e *Encryptor) EncryptFile(data []byte, filepath string) error {
	encrypted, err := e.Encrypt(data)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath, []byte(encrypted), 0600)
}

// DecryptFile reads and decrypts data from file
func (e *Encryptor) DecryptFile(filepath string) ([]byte, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	return e.Decrypt(string(data))
}
