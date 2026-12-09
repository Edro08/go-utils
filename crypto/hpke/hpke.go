// Package hpke implementa cifrado de llave pública híbrido poscuántico según RFC 9180 (HPKE).
//
// Ciphersuite estándar (para interoperabilidad con cualquier librería RFC 9180):
//   - KEM:  MLKEM768-X25519 (híbrido clásico X25519 + poscuántico ML-KEM-768).
//   - KDF:  HKDF-SHA256.
//   - AEAD: AES-256-GCM.
//   - Modo: Base (single-shot Seal/Open, sin AAD, parámetro info opcional).
//
// El ciphertext resultante es la concatenación estándar RFC 9180: enc || ciphertext.
package hpke

import (
	stdhpke "crypto/hpke"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
)

const (
	pemTypePrivate = "HPKE MLKEM768-X25519 PRIVATE KEY"
	pemTypePublic  = "HPKE MLKEM768-X25519 PUBLIC KEY"
)

var (
	ErrGenerateKey           = errors.New("hpke: failed to generate key")
	ErrEncryptFailed         = errors.New("hpke: encrypt failed")
	ErrDecryptFailed         = errors.New("hpke: decrypt failed")
	ErrPrivateKeyNotFound    = errors.New("hpke: private key not found")
	ErrPublicKeyNotFound     = errors.New("hpke: public key not found")
	ErrDecodePEMBlockPrivate = errors.New("hpke: failed to decode PEM block containing private key")
	ErrDecodePEMBlockPublic  = errors.New("hpke: failed to decode PEM block containing public key")
	ErrParsePrivateKey       = errors.New("hpke: failed to parse private key")
	ErrParsePublicKey        = errors.New("hpke: failed to parse public key")
)

// GenerateKey genera un nuevo par de llaves híbrido poscuántico MLKEM768-X25519.
func GenerateKey() (stdhpke.PrivateKey, error) {
	priv, err := stdhpke.MLKEM768X25519().GenerateKey()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrGenerateKey, err)
	}

	return priv, nil
}

// Encrypt cifra plaintext usando HPKE (RFC 9180) con MLKEM768-X25519, HKDF-SHA256 y AES-256-GCM.
// Opcionalmente acepta un slice info para separación de dominio/contexto.
func Encrypt(pubKey stdhpke.PublicKey, plaintext []byte, info ...[]byte) ([]byte, error) {
	if pubKey == nil {
		return nil, fmt.Errorf("%w: public key is nil", ErrEncryptFailed)
	}

	var infoBytes []byte
	if len(info) > 0 {
		infoBytes = info[0]
	}

	ct, err := stdhpke.Seal(pubKey, stdhpke.HKDFSHA256(), stdhpke.AES256GCM(), infoBytes, plaintext)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrEncryptFailed, err)
	}

	return ct, nil
}

// Decrypt descifra un ciphertext HPKE (RFC 9180) generado por Encrypt.
// Si se usó info al cifrar, debe pasarse exactamente el mismo valor.
func Decrypt(privKey stdhpke.PrivateKey, ciphertext []byte, info ...[]byte) ([]byte, error) {
	if privKey == nil {
		return nil, fmt.Errorf("%w: private key is nil", ErrDecryptFailed)
	}

	var infoBytes []byte
	if len(info) > 0 {
		infoBytes = info[0]
	}

	pt, err := stdhpke.Open(privKey, stdhpke.HKDFSHA256(), stdhpke.AES256GCM(), infoBytes, ciphertext)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrDecryptFailed, err)
	}

	return pt, nil
}

// EncodePrivateKeyToPEM codifica una llave privada HPKE MLKEM768-X25519 en formato PEM.
func EncodePrivateKeyToPEM(privKey stdhpke.PrivateKey) ([]byte, error) {
	if privKey == nil {
		return nil, fmt.Errorf("%w: private key is nil", ErrParsePrivateKey)
	}

	raw, err := privKey.Bytes()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrParsePrivateKey, err)
	}

	return pem.EncodeToMemory(&pem.Block{
		Type:  pemTypePrivate,
		Bytes: raw,
	}), nil
}

// EncodePublicKeyToPEM codifica una llave pública HPKE MLKEM768-X25519 en formato PEM.
func EncodePublicKeyToPEM(pubKey stdhpke.PublicKey) ([]byte, error) {
	if pubKey == nil {
		return nil, fmt.Errorf("%w: public key is nil", ErrParsePublicKey)
	}

	return pem.EncodeToMemory(&pem.Block{
		Type:  pemTypePublic,
		Bytes: pubKey.Bytes(),
	}), nil
}

// ParsePrivateKeyFromPEM parsea una llave privada HPKE MLKEM768-X25519 desde formato PEM.
func ParsePrivateKeyFromPEM(pemData []byte) (stdhpke.PrivateKey, error) {
	block, _ := pem.Decode(pemData)
	if block == nil || block.Type != pemTypePrivate {
		return nil, ErrDecodePEMBlockPrivate
	}

	priv, err := stdhpke.MLKEM768X25519().NewPrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrParsePrivateKey, err)
	}

	return priv, nil
}

// ParsePublicKeyFromPEM parsea una llave pública HPKE MLKEM768-X25519 desde formato PEM.
func ParsePublicKeyFromPEM(pemData []byte) (stdhpke.PublicKey, error) {
	block, _ := pem.Decode(pemData)
	if block == nil || block.Type != pemTypePublic {
		return nil, ErrDecodePEMBlockPublic
	}

	pub, err := stdhpke.MLKEM768X25519().NewPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrParsePublicKey, err)
	}

	return pub, nil
}

// ParsePrivateKeyFromPEMFile lee un archivo PEM y parsea una llave privada HPKE MLKEM768-X25519.
func ParsePrivateKeyFromPEMFile(path string) (stdhpke.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrPrivateKeyNotFound, err)
	}

	return ParsePrivateKeyFromPEM(data)
}

// ParsePublicKeyFromPEMFile lee un archivo PEM y parsea una llave pública HPKE MLKEM768-X25519.
func ParsePublicKeyFromPEMFile(path string) (stdhpke.PublicKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrPublicKeyNotFound, err)
	}

	return ParsePublicKeyFromPEM(data)
}
