package hpke

import (
	"bytes"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	priv, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey() unexpected error: %v", err)
	}
	pub := priv.PublicKey()

	otherPriv, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey() unexpected error: %v", err)
	}

	tests := []struct {
		name      string
		plaintext []byte
		info      []byte
	}{
		{
			name:      "Short message without info",
			plaintext: []byte("hola hpke hibrido"),
		},
		{
			name:      "Empty message",
			plaintext: []byte{},
		},
		{
			name:      "Large message with domain info",
			plaintext: bytes.Repeat([]byte("rfc9180-hybrid-payload-"), 500),
			info:      []byte("go-utils:v1:payments"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				ct  []byte
				got []byte
				err error
			)
			if tt.info != nil {
				ct, err = Encrypt(pub, tt.plaintext, tt.info)
			} else {
				ct, err = Encrypt(pub, tt.plaintext)
			}
			if err != nil {
				t.Fatalf("Encrypt() unexpected error: %v", err)
			}

			if tt.info != nil {
				got, err = Decrypt(priv, ct, tt.info)
			} else {
				got, err = Decrypt(priv, ct)
			}
			if err != nil {
				t.Fatalf("Decrypt() unexpected error: %v", err)
			}

			if !bytes.Equal(got, tt.plaintext) {
				t.Errorf("Decrypt() = %q, want %q", got, tt.plaintext)
			}
		})
	}

	t.Run("Mismatched info returns ErrDecryptFailed", func(t *testing.T) {
		ct, err := Encrypt(pub, []byte("secret"), []byte("context-a"))
		if err != nil {
			t.Fatalf("Encrypt() unexpected error: %v", err)
		}

		_, err = Decrypt(priv, ct, []byte("context-b"))
		if !errors.Is(err, ErrDecryptFailed) {
			t.Errorf("Decrypt(wrong info) error = %v, want %v", err, ErrDecryptFailed)
		}
	})

	t.Run("Nil keys return errors", func(t *testing.T) {
		if _, err := Encrypt(nil, []byte("secret")); !errors.Is(err, ErrEncryptFailed) {
			t.Errorf("Encrypt(nil) error = %v, want %v", err, ErrEncryptFailed)
		}
		if _, err := Decrypt(nil, []byte("ciphertext")); !errors.Is(err, ErrDecryptFailed) {
			t.Errorf("Decrypt(nil) error = %v, want %v", err, ErrDecryptFailed)
		}
	})

	t.Run("Wrong private key returns ErrDecryptFailed", func(t *testing.T) {
		ct, err := Encrypt(pub, []byte("secret"))
		if err != nil {
			t.Fatalf("Encrypt() unexpected error: %v", err)
		}

		if _, err := Decrypt(otherPriv, ct); !errors.Is(err, ErrDecryptFailed) {
			t.Errorf("Decrypt(otherPriv) error = %v, want %v", err, ErrDecryptFailed)
		}
	})

	t.Run("Tampered ciphertext returns ErrDecryptFailed", func(t *testing.T) {
		ct, err := Encrypt(pub, []byte("secret"))
		if err != nil {
			t.Fatalf("Encrypt() unexpected error: %v", err)
		}
		ct[len(ct)-1] ^= 0xFF

		if _, err := Decrypt(priv, ct); !errors.Is(err, ErrDecryptFailed) {
			t.Errorf("Decrypt(tampered) error = %v, want %v", err, ErrDecryptFailed)
		}
	})
}

func TestPEM(t *testing.T) {
	priv, err := GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey() unexpected error: %v", err)
	}
	pub := priv.PublicKey()

	privPEM, err := EncodePrivateKeyToPEM(priv)
	if err != nil {
		t.Fatalf("EncodePrivateKeyToPEM() unexpected error: %v", err)
	}
	pubPEM, err := EncodePublicKeyToPEM(pub)
	if err != nil {
		t.Fatalf("EncodePublicKeyToPEM() unexpected error: %v", err)
	}

	parsedPriv, err := ParsePrivateKeyFromPEM(privPEM)
	if err != nil {
		t.Fatalf("ParsePrivateKeyFromPEM() unexpected error: %v", err)
	}
	parsedPub, err := ParsePublicKeyFromPEM(pubPEM)
	if err != nil {
		t.Fatalf("ParsePublicKeyFromPEM() unexpected error: %v", err)
	}

	ct, err := Encrypt(parsedPub, []byte("roundtrip-hpke-pem"))
	if err != nil {
		t.Fatalf("Encrypt() unexpected error: %v", err)
	}
	pt, err := Decrypt(parsedPriv, ct)
	if err != nil {
		t.Fatalf("Decrypt() unexpected error: %v", err)
	}
	if string(pt) != "roundtrip-hpke-pem" {
		t.Errorf("roundtrip got %q, want %q", pt, "roundtrip-hpke-pem")
	}

	t.Run("Nil keys on encode return parse error", func(t *testing.T) {
		if _, err := EncodePrivateKeyToPEM(nil); !errors.Is(err, ErrParsePrivateKey) {
			t.Errorf("EncodePrivateKeyToPEM(nil) error = %v, want %v", err, ErrParsePrivateKey)
		}
		if _, err := EncodePublicKeyToPEM(nil); !errors.Is(err, ErrParsePublicKey) {
			t.Errorf("EncodePublicKeyToPEM(nil) error = %v, want %v", err, ErrParsePublicKey)
		}
	})

	t.Run("Wrong PEM block type returns decode error", func(t *testing.T) {
		if _, err := ParsePrivateKeyFromPEM(pubPEM); !errors.Is(err, ErrDecodePEMBlockPrivate) {
			t.Errorf("ParsePrivateKeyFromPEM(pubPEM) error = %v, want %v", err, ErrDecodePEMBlockPrivate)
		}
		if _, err := ParsePublicKeyFromPEM(privPEM); !errors.Is(err, ErrDecodePEMBlockPublic) {
			t.Errorf("ParsePublicKeyFromPEM(privPEM) error = %v, want %v", err, ErrDecodePEMBlockPublic)
		}
	})

	t.Run("Corrupted key bytes return parse error", func(t *testing.T) {
		badPriv := pem.EncodeToMemory(&pem.Block{Type: pemTypePrivate, Bytes: []byte("bad")})
		badPub := pem.EncodeToMemory(&pem.Block{Type: pemTypePublic, Bytes: []byte("bad")})

		if _, err := ParsePrivateKeyFromPEM(badPriv); !errors.Is(err, ErrParsePrivateKey) {
			t.Errorf("ParsePrivateKeyFromPEM(bad) error = %v, want %v", err, ErrParsePrivateKey)
		}
		if _, err := ParsePublicKeyFromPEM(badPub); !errors.Is(err, ErrParsePublicKey) {
			t.Errorf("ParsePublicKeyFromPEM(bad) error = %v, want %v", err, ErrParsePublicKey)
		}
	})

	t.Run("PEM files load and report missing files", func(t *testing.T) {
		dir := t.TempDir()
		privPath := filepath.Join(dir, "hpke_priv.pem")
		pubPath := filepath.Join(dir, "hpke_pub.pem")

		if err := os.WriteFile(privPath, privPEM, 0600); err != nil {
			t.Fatalf("failed to write private key file: %v", err)
		}
		if err := os.WriteFile(pubPath, pubPEM, 0600); err != nil {
			t.Fatalf("failed to write public key file: %v", err)
		}

		if _, err := ParsePrivateKeyFromPEMFile(privPath); err != nil {
			t.Errorf("ParsePrivateKeyFromPEMFile() unexpected error: %v", err)
		}
		if _, err := ParsePublicKeyFromPEMFile(pubPath); err != nil {
			t.Errorf("ParsePublicKeyFromPEMFile() unexpected error: %v", err)
		}
		if _, err := ParsePrivateKeyFromPEMFile(filepath.Join(dir, "missing.pem")); !errors.Is(err, ErrPrivateKeyNotFound) {
			t.Errorf("ParsePrivateKeyFromPEMFile(missing) error = %v, want %v", err, ErrPrivateKeyNotFound)
		}
		if _, err := ParsePublicKeyFromPEMFile(filepath.Join(dir, "missing.pem")); !errors.Is(err, ErrPublicKeyNotFound) {
			t.Errorf("ParsePublicKeyFromPEMFile(missing) error = %v, want %v", err, ErrPublicKeyNotFound)
		}
	})
}
