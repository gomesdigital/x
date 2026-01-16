package crypto

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	encryptor := NewEncryptor("test-password-123")

	plaintext := []byte("Hello, World! This is a secret message.")

	// Encrypt
	ciphertext, err := encryptor.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	// Ciphertext should be different from plaintext
	if ciphertext == string(plaintext) {
		t.Error("Ciphertext should not equal plaintext")
	}

	// Decrypt
	decrypted, err := encryptor.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}

	// Decrypted should match original
	if !bytes.Equal(decrypted, plaintext) {
		t.Errorf("Decrypted = %s, want %s", decrypted, plaintext)
	}
}

func TestEncryptDecryptEmptyData(t *testing.T) {
	encryptor := NewEncryptor("password")

	plaintext := []byte("")

	ciphertext, err := encryptor.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt empty data failed: %v", err)
	}

	decrypted, err := encryptor.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decrypt empty data failed: %v", err)
	}

	if !bytes.Equal(decrypted, plaintext) {
		t.Errorf("Decrypted = %s, want empty", decrypted)
	}
}

func TestEncryptDecryptLargeData(t *testing.T) {
	encryptor := NewEncryptor("password")

	// Create large plaintext
	plaintext := make([]byte, 1024*1024) // 1MB
	for i := range plaintext {
		plaintext[i] = byte(i % 256)
	}

	ciphertext, err := encryptor.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt large data failed: %v", err)
	}

	decrypted, err := encryptor.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decrypt large data failed: %v", err)
	}

	if !bytes.Equal(decrypted, plaintext) {
		t.Error("Decrypted data doesn't match original")
	}
}

func TestDecryptWithWrongPassword(t *testing.T) {
	encryptor1 := NewEncryptor("correct-password")
	encryptor2 := NewEncryptor("wrong-password")

	plaintext := []byte("Secret data")

	ciphertext, err := encryptor1.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	_, err = encryptor2.Decrypt(ciphertext)
	if err == nil {
		t.Error("Decrypt should fail with wrong password")
	}
}

func TestEncryptUniqueEachTime(t *testing.T) {
	encryptor := NewEncryptor("password")
	plaintext := []byte("Same message")

	// Encrypt same message twice
	ciphertext1, _ := encryptor.Encrypt(plaintext)
	ciphertext2, _ := encryptor.Encrypt(plaintext)

	// Due to random salt and nonce, ciphertexts should be different
	if ciphertext1 == ciphertext2 {
		t.Error("Same plaintext should produce different ciphertexts")
	}
}

func TestEncryptDecryptFile(t *testing.T) {
	encryptor := NewEncryptor("file-password")

	// Create temp directory
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.enc")

	plaintext := []byte("File content to encrypt")

	// Encrypt to file
	err := encryptor.EncryptFile(plaintext, testFile)
	if err != nil {
		t.Fatalf("EncryptFile failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Fatal("Encrypted file was not created")
	}

	// Decrypt from file
	decrypted, err := encryptor.DecryptFile(testFile)
	if err != nil {
		t.Fatalf("DecryptFile failed: %v", err)
	}

	if !bytes.Equal(decrypted, plaintext) {
		t.Errorf("Decrypted file content = %s, want %s", decrypted, plaintext)
	}
}

func TestDecryptInvalidCiphertext(t *testing.T) {
	encryptor := NewEncryptor("password")

	// Test various invalid inputs
	testCases := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"short", "abc"},
		{"invalid base64", "not-valid-base64!!!"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := encryptor.Decrypt(tc.input)
			if err == nil {
				t.Errorf("Decrypt should fail for %s input", tc.name)
			}
		})
	}
}
