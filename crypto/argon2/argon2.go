package argon2

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	minSaltLength = 8
	minKeyLength  = 16
)

var (
	ErrInvalidParams       = errors.New("argon2: invalid parameters")
	ErrGenerateSalt        = errors.New("argon2: failed to generate salt")
	ErrInvalidHashFormat   = errors.New("argon2: invalid encoded hash format")
	ErrIncompatibleVersion = errors.New("argon2: incompatible argon2 version")
)

// Params define los parámetros de costo de Argon2id.
type Params struct {
	Memory      uint32 // Memoria en KiB (por defecto: 64 MiB = 65536).
	Iterations  uint32 // Número de iteraciones (por defecto: 3).
	Parallelism uint8  // Hilos de paralelismo (por defecto: 2).
	SaltLength  uint32 // Longitud del salt en bytes (por defecto: 16).
	KeyLength   uint32 // Longitud del hash/clave derivada en bytes (por defecto: 32).
}

// DefaultParams devuelve los parámetros recomendados (OWASP) para Argon2id.
func DefaultParams() Params {
	return Params{
		Memory:      64 * 1024,
		Iterations:  3,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	}
}

func resolveParams(params []Params) (Params, error) {
	p := DefaultParams()
	if len(params) > 0 {
		p = params[0]
	}

	if p.Memory == 0 || p.Iterations == 0 || p.Parallelism == 0 {
		return Params{}, fmt.Errorf("%w: memory, iterations, and parallelism must be greater than zero", ErrInvalidParams)
	}
	if p.SaltLength < minSaltLength {
		return Params{}, fmt.Errorf("%w: salt length must be at least %d bytes", ErrInvalidParams, minSaltLength)
	}
	if p.KeyLength < minKeyLength {
		return Params{}, fmt.Errorf("%w: key length must be at least %d bytes", ErrInvalidParams, minKeyLength)
	}

	return p, nil
}

// Hash genera un hash Argon2id de password en formato estándar PHC:
// $argon2id$v=19$m=<memory>,t=<iterations>,p=<parallelism>$<salt>$<hash>
// Si no se especifican params, usa DefaultParams().
func Hash(password string, params ...Params) (string, error) {
	p, err := resolveParams(params)
	if err != nil {
		return "", err
	}

	salt := make([]byte, p.SaltLength)
	if _, err = io.ReadFull(rand.Reader, salt); err != nil {
		return "", fmt.Errorf("%w: %s", ErrGenerateSalt, err)
	}

	hash := argon2.IDKey([]byte(password), salt, p.Iterations, p.Memory, p.Parallelism, p.KeyLength)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encoded := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.Memory, p.Iterations, p.Parallelism, b64Salt, b64Hash)

	return encoded, nil
}

// Verify compara password en tiempo constante contra un hash Argon2id en formato PHC.
func Verify(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, ErrInvalidHashFormat
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return false, fmt.Errorf("%w: invalid version segment", ErrInvalidHashFormat)
	}
	if version != argon2.Version {
		return false, fmt.Errorf("%w: got %d, want %d", ErrIncompatibleVersion, version, argon2.Version)
	}

	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		return false, fmt.Errorf("%w: invalid params segment", ErrInvalidHashFormat)
	}
	if memory == 0 || iterations == 0 || parallelism == 0 {
		return false, fmt.Errorf("%w: params must be greater than zero", ErrInvalidHashFormat)
	}

	salt, err := base64.RawStdEncoding.Strict().DecodeString(parts[4])
	if err != nil || len(salt) < minSaltLength {
		return false, fmt.Errorf("%w: invalid salt", ErrInvalidHashFormat)
	}

	hash, err := base64.RawStdEncoding.Strict().DecodeString(parts[5])
	if err != nil || len(hash) < minKeyLength {
		return false, fmt.Errorf("%w: invalid hash", ErrInvalidHashFormat)
	}

	keyLen := uint32(len(hash))
	computed := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keyLen)

	return subtle.ConstantTimeCompare(hash, computed) == 1, nil
}

// DeriveKey deriva una clave simétrica de longitud KeyLength bytes (32 por defecto, ideal para AES-256)
// a partir de password y salt usando Argon2id.
func DeriveKey(password, salt []byte, params ...Params) ([]byte, error) {
	p := DefaultParams()
	if len(params) > 0 {
		p = params[0]
		if p.SaltLength == 0 {
			p.SaltLength = uint32(len(salt))
		}
	}

	if p.Memory == 0 || p.Iterations == 0 || p.Parallelism == 0 {
		return nil, fmt.Errorf("%w: memory, iterations, and parallelism must be greater than zero", ErrInvalidParams)
	}
	if len(salt) < minSaltLength {
		return nil, fmt.Errorf("%w: salt must be at least %d bytes", ErrInvalidParams, minSaltLength)
	}
	if p.KeyLength < minKeyLength {
		return nil, fmt.Errorf("%w: key length must be at least %d bytes", ErrInvalidParams, minKeyLength)
	}

	return argon2.IDKey(password, salt, p.Iterations, p.Memory, p.Parallelism, p.KeyLength), nil
}
