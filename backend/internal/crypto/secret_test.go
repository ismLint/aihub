package crypto

import (
	"bytes"
	"testing"
)

func TestSecretBoxEncryptDecrypt(t *testing.T) {
	box, err := NewSecretBox(bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, nonce, err := box.Encrypt([]byte("provider-api-key"))
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := box.Decrypt(ciphertext, nonce)
	if err != nil || string(plaintext) != "provider-api-key" {
		t.Fatalf("decrypted plaintext = %q, error = %v", plaintext, err)
	}
	if _, _, err := box.Encrypt(nil); err == nil {
		t.Fatal("empty plaintext was accepted")
	}
}

func TestSecretBoxNonceAndTamperProtection(t *testing.T) {
	box, err := NewSecretBox(bytes.Repeat([]byte{2}, 32))
	if err != nil {
		t.Fatal(err)
	}
	first, nonce1, _ := box.Encrypt([]byte("same-key"))
	second, nonce2, _ := box.Encrypt([]byte("same-key"))
	if bytes.Equal(nonce1, nonce2) || bytes.Equal(first, second) {
		t.Fatal("encryption did not use unique nonce")
	}
	first[0] ^= 1
	if _, err := box.Decrypt(first, nonce1); err == nil {
		t.Fatal("tampered ciphertext was accepted")
	}
	if _, err := box.Decrypt(second, []byte("short")); err == nil {
		t.Fatal("invalid nonce was accepted")
	}
	other, _ := NewSecretBox(bytes.Repeat([]byte{3}, 32))
	if _, err := other.Decrypt(second, nonce2); err == nil {
		t.Fatal("ciphertext decrypted with wrong key")
	}
}
