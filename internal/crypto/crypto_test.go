package crypto

import (
	"strings"
	"testing"
)

func withKey(t *testing.T, key string) {
	t.Helper()
	t.Cleanup(SetKeyForTesting(key))
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	k, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	withKey(t, k)

	ct, err := Encrypt("super-secret-password")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if !strings.HasPrefix(ct, Prefix) {
		t.Fatalf("expected ciphertext to have prefix %q, got %q", Prefix, ct)
	}
	if ct == "super-secret-password" {
		t.Fatal("ciphertext must not equal plaintext")
	}

	pt, err := Decrypt(ct)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if pt != "super-secret-password" {
		t.Fatalf("expected decrypted plaintext %q, got %q", "super-secret-password", pt)
	}
}

func TestEncryptDisabledWithoutKey(t *testing.T) {
	withKey(t, "")
	if Enabled() {
		t.Fatal("expected Enabled() to be false with no key set")
	}
	ct, err := Encrypt("plaintext-value")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if ct != "plaintext-value" {
		t.Fatalf("expected Encrypt to pass through unchanged, got %q", ct)
	}
}

func TestDecryptPlaintextPassthrough(t *testing.T) {
	k, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	withKey(t, k)

	pt, err := Decrypt("just-a-plain-string")
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if pt != "just-a-plain-string" {
		t.Fatalf("expected passthrough, got %q", pt)
	}
}

func TestDecryptWithoutKeyFails(t *testing.T) {
	k, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	withKey(t, k)
	ct, err := Encrypt("secret")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	withKey(t, "")
	_, err = Decrypt(ct)
	if err != ErrNoKey {
		t.Fatalf("expected ErrNoKey, got %v", err)
	}
}

func TestEncryptIdempotentOnAlreadyEncrypted(t *testing.T) {
	k, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	withKey(t, k)

	ct, err := Encrypt("secret")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	ct2, err := Encrypt(ct)
	if err != nil {
		t.Fatalf("Encrypt (second pass): %v", err)
	}
	if ct2 != ct {
		t.Fatal("expected Encrypt on already-encrypted value to be a no-op")
	}
}

func TestEncryptEmptyStringPassthrough(t *testing.T) {
	k, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	withKey(t, k)

	ct, err := Encrypt("")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if ct != "" {
		t.Fatalf("expected empty string to pass through, got %q", ct)
	}
}

func TestInvalidKeyRejected(t *testing.T) {
	withKey(t, "not-valid-base64!!!")
	_, err := Encrypt("secret")
	if err != ErrInvalidKey {
		t.Fatalf("expected ErrInvalidKey, got %v", err)
	}
}

func TestWrongKeyFailsToDecrypt(t *testing.T) {
	k1, _ := GenerateKey()
	withKey(t, k1)
	ct, err := Encrypt("secret")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	k2, _ := GenerateKey()
	withKey(t, k2)
	_, err = Decrypt(ct)
	if err == nil {
		t.Fatal("expected decryption with the wrong key to fail")
	}
}
