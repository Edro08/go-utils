package mlkem

import (
	"bytes"
	"crypto/mlkem"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestEncapsulateDecapsulate768(t *testing.T) {
	dk, err := GenerateKey768()
	if err != nil {
		t.Fatalf("GenerateKey768() unexpected error: %v", err)
	}
	ek := dk.EncapsulationKey()

	otherDK, err := GenerateKey768()
	if err != nil {
		t.Fatalf("GenerateKey768() unexpected error: %v", err)
	}

	sharedKey, ct, err := Encapsulate768(ek)
	if err != nil {
		t.Fatalf("Encapsulate768() unexpected error: %v", err)
	}
	if len(sharedKey) != mlkem.SharedKeySize {
		t.Errorf("len(sharedKey) = %d, want %d", len(sharedKey), mlkem.SharedKeySize)
	}
	if len(ct) != mlkem.CiphertextSize768 {
		t.Errorf("len(ct) = %d, want %d", len(ct), mlkem.CiphertextSize768)
	}

	recovered, err := Decapsulate768(dk, ct)
	if err != nil {
		t.Fatalf("Decapsulate768() unexpected error: %v", err)
	}
	if !bytes.Equal(sharedKey, recovered) {
		t.Errorf("Decapsulate768() shared keys do not match")
	}

	// En ML-KEM (implicit rejection), una llave privada distinta devuelve una clave pseudoaleatoria distinta sin error.
	wrongKey, err := Decapsulate768(otherDK, ct)
	if err != nil {
		t.Fatalf("Decapsulate768(otherDK) unexpected error: %v", err)
	}
	if bytes.Equal(sharedKey, wrongKey) {
		t.Errorf("Decapsulate768(otherDK) unexpectedly matched original shared key")
	}

	t.Run("Nil encapsulation key returns ErrEncapsulateFailed", func(t *testing.T) {
		_, _, err := Encapsulate768(nil)
		if !errors.Is(err, ErrEncapsulateFailed) {
			t.Errorf("Encapsulate768(nil) error = %v, want %v", err, ErrEncapsulateFailed)
		}
	})

	t.Run("Nil decapsulation key returns ErrDecapsulateFailed", func(t *testing.T) {
		_, err := Decapsulate768(nil, ct)
		if !errors.Is(err, ErrDecapsulateFailed) {
			t.Errorf("Decapsulate768(nil) error = %v, want %v", err, ErrDecapsulateFailed)
		}
	})

	t.Run("Invalid ciphertext length returns ErrDecapsulateFailed", func(t *testing.T) {
		_, err := Decapsulate768(dk, []byte("short"))
		if !errors.Is(err, ErrDecapsulateFailed) {
			t.Errorf("Decapsulate768(short) error = %v, want %v", err, ErrDecapsulateFailed)
		}
	})
}

func TestEncapsulateDecapsulate1024(t *testing.T) {
	dk, err := GenerateKey1024()
	if err != nil {
		t.Fatalf("GenerateKey1024() unexpected error: %v", err)
	}
	ek := dk.EncapsulationKey()

	sharedKey, ct, err := Encapsulate1024(ek)
	if err != nil {
		t.Fatalf("Encapsulate1024() unexpected error: %v", err)
	}
	if len(sharedKey) != mlkem.SharedKeySize {
		t.Errorf("len(sharedKey) = %d, want %d", len(sharedKey), mlkem.SharedKeySize)
	}
	if len(ct) != mlkem.CiphertextSize1024 {
		t.Errorf("len(ct) = %d, want %d", len(ct), mlkem.CiphertextSize1024)
	}

	recovered, err := Decapsulate1024(dk, ct)
	if err != nil {
		t.Fatalf("Decapsulate1024() unexpected error: %v", err)
	}
	if !bytes.Equal(sharedKey, recovered) {
		t.Errorf("Decapsulate1024() shared keys do not match")
	}

	t.Run("Nil encapsulation key returns ErrEncapsulateFailed", func(t *testing.T) {
		_, _, err := Encapsulate1024(nil)
		if !errors.Is(err, ErrEncapsulateFailed) {
			t.Errorf("Encapsulate1024(nil) error = %v, want %v", err, ErrEncapsulateFailed)
		}
	})

	t.Run("Nil decapsulation key returns ErrDecapsulateFailed", func(t *testing.T) {
		_, err := Decapsulate1024(nil, ct)
		if !errors.Is(err, ErrDecapsulateFailed) {
			t.Errorf("Decapsulate1024(nil) error = %v, want %v", err, ErrDecapsulateFailed)
		}
	})

	t.Run("Invalid ciphertext length returns ErrDecapsulateFailed", func(t *testing.T) {
		_, err := Decapsulate1024(dk, []byte("short"))
		if !errors.Is(err, ErrDecapsulateFailed) {
			t.Errorf("Decapsulate1024(short) error = %v, want %v", err, ErrDecapsulateFailed)
		}
	})
}

func TestPEM768(t *testing.T) {
	dk, err := GenerateKey768()
	if err != nil {
		t.Fatalf("GenerateKey768() unexpected error: %v", err)
	}
	ek := dk.EncapsulationKey()

	privPEM, err := EncodePrivateKey768ToPEM(dk)
	if err != nil {
		t.Fatalf("EncodePrivateKey768ToPEM() unexpected error: %v", err)
	}
	pubPEM, err := EncodePublicKey768ToPEM(ek)
	if err != nil {
		t.Fatalf("EncodePublicKey768ToPEM() unexpected error: %v", err)
	}

	parsedDK, err := ParsePrivateKey768FromPEM(privPEM)
	if err != nil {
		t.Fatalf("ParsePrivateKey768FromPEM() unexpected error: %v", err)
	}
	parsedEK, err := ParsePublicKey768FromPEM(pubPEM)
	if err != nil {
		t.Fatalf("ParsePublicKey768FromPEM() unexpected error: %v", err)
	}

	sk1, ct, err := Encapsulate768(parsedEK)
	if err != nil {
		t.Fatalf("Encapsulate768() unexpected error: %v", err)
	}
	sk2, err := Decapsulate768(parsedDK, ct)
	if err != nil {
		t.Fatalf("Decapsulate768() unexpected error: %v", err)
	}
	if !bytes.Equal(sk1, sk2) {
		t.Errorf("roundtrip PEM shared keys do not match")
	}

	t.Run("Nil keys on encode return parse error", func(t *testing.T) {
		if _, err := EncodePrivateKey768ToPEM(nil); !errors.Is(err, ErrParsePrivateKey) {
			t.Errorf("EncodePrivateKey768ToPEM(nil) error = %v, want %v", err, ErrParsePrivateKey)
		}
		if _, err := EncodePublicKey768ToPEM(nil); !errors.Is(err, ErrParsePublicKey) {
			t.Errorf("EncodePublicKey768ToPEM(nil) error = %v, want %v", err, ErrParsePublicKey)
		}
	})

	t.Run("Invalid PEM blocks return decode errors", func(t *testing.T) {
		if _, err := ParsePrivateKey768FromPEM(pubPEM); !errors.Is(err, ErrDecodePEMBlockPrivate) {
			t.Errorf("ParsePrivateKey768FromPEM(pubPEM) error = %v, want %v", err, ErrDecodePEMBlockPrivate)
		}
		if _, err := ParsePublicKey768FromPEM(privPEM); !errors.Is(err, ErrDecodePEMBlockPublic) {
			t.Errorf("ParsePublicKey768FromPEM(privPEM) error = %v, want %v", err, ErrDecodePEMBlockPublic)
		}
	})

	t.Run("Corrupted key bytes return parse errors", func(t *testing.T) {
		badPriv := pem.EncodeToMemory(&pem.Block{Type: pemTypePrivate768, Bytes: []byte("bad")})
		badPub := pem.EncodeToMemory(&pem.Block{Type: pemTypePublic768, Bytes: []byte("bad")})

		if _, err := ParsePrivateKey768FromPEM(badPriv); !errors.Is(err, ErrParsePrivateKey) {
			t.Errorf("ParsePrivateKey768FromPEM(bad) error = %v, want %v", err, ErrParsePrivateKey)
		}
		if _, err := ParsePublicKey768FromPEM(badPub); !errors.Is(err, ErrParsePublicKey) {
			t.Errorf("ParsePublicKey768FromPEM(bad) error = %v, want %v", err, ErrParsePublicKey)
		}
	})

	t.Run("PEM files load and report missing files", func(t *testing.T) {
		dir := t.TempDir()
		privPath := filepath.Join(dir, "mlkem768_priv.pem")
		pubPath := filepath.Join(dir, "mlkem768_pub.pem")

		if err := os.WriteFile(privPath, privPEM, 0600); err != nil {
			t.Fatalf("failed to write private key file: %v", err)
		}
		if err := os.WriteFile(pubPath, pubPEM, 0600); err != nil {
			t.Fatalf("failed to write public key file: %v", err)
		}

		if _, err := ParsePrivateKey768FromPEMFile(privPath); err != nil {
			t.Errorf("ParsePrivateKey768FromPEMFile() unexpected error: %v", err)
		}
		if _, err := ParsePublicKey768FromPEMFile(pubPath); err != nil {
			t.Errorf("ParsePublicKey768FromPEMFile() unexpected error: %v", err)
		}
		if _, err := ParsePrivateKey768FromPEMFile(filepath.Join(dir, "missing.pem")); !errors.Is(err, ErrPrivateKeyNotFound) {
			t.Errorf("ParsePrivateKey768FromPEMFile(missing) error = %v, want %v", err, ErrPrivateKeyNotFound)
		}
		if _, err := ParsePublicKey768FromPEMFile(filepath.Join(dir, "missing.pem")); !errors.Is(err, ErrPublicKeyNotFound) {
			t.Errorf("ParsePublicKey768FromPEMFile(missing) error = %v, want %v", err, ErrPublicKeyNotFound)
		}
	})
}

func TestPEM1024(t *testing.T) {
	dk, err := GenerateKey1024()
	if err != nil {
		t.Fatalf("GenerateKey1024() unexpected error: %v", err)
	}
	ek := dk.EncapsulationKey()

	privPEM, err := EncodePrivateKey1024ToPEM(dk)
	if err != nil {
		t.Fatalf("EncodePrivateKey1024ToPEM() unexpected error: %v", err)
	}
	pubPEM, err := EncodePublicKey1024ToPEM(ek)
	if err != nil {
		t.Fatalf("EncodePublicKey1024ToPEM() unexpected error: %v", err)
	}

	parsedDK, err := ParsePrivateKey1024FromPEM(privPEM)
	if err != nil {
		t.Fatalf("ParsePrivateKey1024FromPEM() unexpected error: %v", err)
	}
	parsedEK, err := ParsePublicKey1024FromPEM(pubPEM)
	if err != nil {
		t.Fatalf("ParsePublicKey1024FromPEM() unexpected error: %v", err)
	}

	sk1, ct, err := Encapsulate1024(parsedEK)
	if err != nil {
		t.Fatalf("Encapsulate1024() unexpected error: %v", err)
	}
	sk2, err := Decapsulate1024(parsedDK, ct)
	if err != nil {
		t.Fatalf("Decapsulate1024() unexpected error: %v", err)
	}
	if !bytes.Equal(sk1, sk2) {
		t.Errorf("roundtrip PEM shared keys do not match")
	}

	t.Run("Nil keys on encode return parse error", func(t *testing.T) {
		if _, err := EncodePrivateKey1024ToPEM(nil); !errors.Is(err, ErrParsePrivateKey) {
			t.Errorf("EncodePrivateKey1024ToPEM(nil) error = %v, want %v", err, ErrParsePrivateKey)
		}
		if _, err := EncodePublicKey1024ToPEM(nil); !errors.Is(err, ErrParsePublicKey) {
			t.Errorf("EncodePublicKey1024ToPEM(nil) error = %v, want %v", err, ErrParsePublicKey)
		}
	})

	t.Run("Invalid PEM blocks return decode errors", func(t *testing.T) {
		if _, err := ParsePrivateKey1024FromPEM(pubPEM); !errors.Is(err, ErrDecodePEMBlockPrivate) {
			t.Errorf("ParsePrivateKey1024FromPEM(pubPEM) error = %v, want %v", err, ErrDecodePEMBlockPrivate)
		}
		if _, err := ParsePublicKey1024FromPEM(privPEM); !errors.Is(err, ErrDecodePEMBlockPublic) {
			t.Errorf("ParsePublicKey1024FromPEM(privPEM) error = %v, want %v", err, ErrDecodePEMBlockPublic)
		}
	})

	t.Run("Corrupted key bytes return parse errors", func(t *testing.T) {
		badPriv := pem.EncodeToMemory(&pem.Block{Type: pemTypePrivate1024, Bytes: []byte("bad")})
		badPub := pem.EncodeToMemory(&pem.Block{Type: pemTypePublic1024, Bytes: []byte("bad")})

		if _, err := ParsePrivateKey1024FromPEM(badPriv); !errors.Is(err, ErrParsePrivateKey) {
			t.Errorf("ParsePrivateKey1024FromPEM(bad) error = %v, want %v", err, ErrParsePrivateKey)
		}
		if _, err := ParsePublicKey1024FromPEM(badPub); !errors.Is(err, ErrParsePublicKey) {
			t.Errorf("ParsePublicKey1024FromPEM(bad) error = %v, want %v", err, ErrParsePublicKey)
		}
	})

	t.Run("PEM files load and report missing files", func(t *testing.T) {
		dir := t.TempDir()
		privPath := filepath.Join(dir, "mlkem1024_priv.pem")
		pubPath := filepath.Join(dir, "mlkem1024_pub.pem")

		if err := os.WriteFile(privPath, privPEM, 0600); err != nil {
			t.Fatalf("failed to write private key file: %v", err)
		}
		if err := os.WriteFile(pubPath, pubPEM, 0600); err != nil {
			t.Fatalf("failed to write public key file: %v", err)
		}

		if _, err := ParsePrivateKey1024FromPEMFile(privPath); err != nil {
			t.Errorf("ParsePrivateKey1024FromPEMFile() unexpected error: %v", err)
		}
		if _, err := ParsePublicKey1024FromPEMFile(pubPath); err != nil {
			t.Errorf("ParsePublicKey1024FromPEMFile() unexpected error: %v", err)
		}
		if _, err := ParsePrivateKey1024FromPEMFile(filepath.Join(dir, "missing.pem")); !errors.Is(err, ErrPrivateKeyNotFound) {
			t.Errorf("ParsePrivateKey1024FromPEMFile(missing) error = %v, want %v", err, ErrPrivateKeyNotFound)
		}
		if _, err := ParsePublicKey1024FromPEMFile(filepath.Join(dir, "missing.pem")); !errors.Is(err, ErrPublicKeyNotFound) {
			t.Errorf("ParsePublicKey1024FromPEMFile(missing) error = %v, want %v", err, ErrPublicKeyNotFound)
		}
	})
}
