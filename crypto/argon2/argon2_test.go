package argon2

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func fastTestParams() Params {
	return Params{
		Memory:      8 * 1024,
		Iterations:  1,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	}
}

func TestHashAndVerify(t *testing.T) {
	t.Run("DefaultParams hash and verify", func(t *testing.T) {
		encoded, err := Hash("super-secret-password")
		if err != nil {
			t.Fatalf("Hash() unexpected error: %v", err)
		}
		if !strings.HasPrefix(encoded, "$argon2id$v=19$m=65536,t=3,p=2$") {
			t.Errorf("Hash() unexpected PHC prefix: %s", encoded)
		}

		ok, err := Verify("super-secret-password", encoded)
		if err != nil {
			t.Fatalf("Verify() unexpected error: %v", err)
		}
		if !ok {
			t.Errorf("Verify() = false, want true")
		}

		ok, err = Verify("wrong-password", encoded)
		if err != nil {
			t.Fatalf("Verify(wrong) unexpected error: %v", err)
		}
		if ok {
			t.Errorf("Verify(wrong) = true, want false")
		}
	})

	t.Run("Same password produces unique hashes due to random salt", func(t *testing.T) {
		p := fastTestParams()
		h1, err := Hash("same-password", p)
		if err != nil {
			t.Fatalf("Hash() error: %v", err)
		}
		h2, err := Hash("same-password", p)
		if err != nil {
			t.Fatalf("Hash() error: %v", err)
		}
		if h1 == h2 {
			t.Errorf("expected distinct hashes for same password, got identical %q", h1)
		}
	})
}

func TestHash_InvalidParams(t *testing.T) {
	tests := []struct {
		name   string
		params Params
	}{
		{
			name:   "Zero memory",
			params: Params{Memory: 0, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 32},
		},
		{
			name:   "Zero iterations",
			params: Params{Memory: 8192, Iterations: 0, Parallelism: 1, SaltLength: 16, KeyLength: 32},
		},
		{
			name:   "Zero parallelism",
			params: Params{Memory: 8192, Iterations: 1, Parallelism: 0, SaltLength: 16, KeyLength: 32},
		},
		{
			name:   "Salt too short",
			params: Params{Memory: 8192, Iterations: 1, Parallelism: 1, SaltLength: 4, KeyLength: 32},
		},
		{
			name:   "Key too short",
			params: Params{Memory: 8192, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 8},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Hash("password", tt.params)
			if !errors.Is(err, ErrInvalidParams) {
				t.Errorf("Hash() error = %v, want %v", err, ErrInvalidParams)
			}
		})
	}
}

func TestVerify_InvalidFormats(t *testing.T) {
	tests := []struct {
		name      string
		encoded   string
		targetErr error
	}{
		{
			name:      "Empty string",
			encoded:   "",
			targetErr: ErrInvalidHashFormat,
		},
		{
			name:      "Wrong algorithm",
			encoded:   "$argon2i$v=19$m=8192,t=1,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
			targetErr: ErrInvalidHashFormat,
		},
		{
			name:      "Invalid version format",
			encoded:   "$argon2id$v=abc$m=8192,t=1,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
			targetErr: ErrInvalidHashFormat,
		},
		{
			name:      "Incompatible version",
			encoded:   "$argon2id$v=18$m=8192,t=1,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
			targetErr: ErrIncompatibleVersion,
		},
		{
			name:      "Invalid params segment",
			encoded:   "$argon2id$v=19$badparams$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
			targetErr: ErrInvalidHashFormat,
		},
		{
			name:      "Zero params in encoded hash",
			encoded:   "$argon2id$v=19$m=0,t=1,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
			targetErr: ErrInvalidHashFormat,
		},
		{
			name:      "Invalid base64 salt",
			encoded:   "$argon2id$v=19$m=8192,t=1,p=1$!!!not-base64!!!$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
			targetErr: ErrInvalidHashFormat,
		},
		{
			name:      "Salt too short",
			encoded:   "$argon2id$v=19$m=8192,t=1,p=1$AAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
			targetErr: ErrInvalidHashFormat,
		},
		{
			name:      "Invalid base64 hash",
			encoded:   "$argon2id$v=19$m=8192,t=1,p=1$AAAAAAAAAAAAAAAAAAAAAA$!!!not-base64!!!",
			targetErr: ErrInvalidHashFormat,
		},
		{
			name:      "Hash too short",
			encoded:   "$argon2id$v=19$m=8192,t=1,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAA",
			targetErr: ErrInvalidHashFormat,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := Verify("password", tt.encoded)
			if ok {
				t.Errorf("Verify() = true, want false")
			}
			if !errors.Is(err, tt.targetErr) {
				t.Errorf("Verify() error = %v, want %v", err, tt.targetErr)
			}
		})
	}
}

func TestDeriveKey(t *testing.T) {
	salt := []byte("0123456789abcdef")

	t.Run("Deterministic derivation with same password and salt", func(t *testing.T) {
		p := fastTestParams()
		k1, err := DeriveKey([]byte("my-passphrase"), salt, p)
		if err != nil {
			t.Fatalf("DeriveKey() unexpected error: %v", err)
		}
		k2, err := DeriveKey([]byte("my-passphrase"), salt, p)
		if err != nil {
			t.Fatalf("DeriveKey() unexpected error: %v", err)
		}
		if len(k1) != 32 {
			t.Errorf("len(key) = %d, want 32", len(k1))
		}
		if !bytes.Equal(k1, k2) {
			t.Errorf("DeriveKey() not deterministic for identical inputs")
		}
	})

	t.Run("Default params returns 32-byte key", func(t *testing.T) {
		k, err := DeriveKey([]byte("my-passphrase"), salt)
		if err != nil {
			t.Fatalf("DeriveKey() unexpected error: %v", err)
		}
		if len(k) != 32 {
			t.Errorf("len(key) = %d, want 32", len(k))
		}
	})

	t.Run("Invalid inputs return ErrInvalidParams", func(t *testing.T) {
		if _, err := DeriveKey([]byte("pass"), []byte("short"), fastTestParams()); !errors.Is(err, ErrInvalidParams) {
			t.Errorf("DeriveKey(short salt) error = %v, want %v", err, ErrInvalidParams)
		}
		badParams := Params{Memory: 0, Iterations: 1, Parallelism: 1, KeyLength: 32}
		if _, err := DeriveKey([]byte("pass"), salt, badParams); !errors.Is(err, ErrInvalidParams) {
			t.Errorf("DeriveKey(zero memory) error = %v, want %v", err, ErrInvalidParams)
		}
		shortKey := Params{Memory: 8192, Iterations: 1, Parallelism: 1, KeyLength: 8}
		if _, err := DeriveKey([]byte("pass"), salt, shortKey); !errors.Is(err, ErrInvalidParams) {
			t.Errorf("DeriveKey(short key) error = %v, want %v", err, ErrInvalidParams)
		}
	})
}
