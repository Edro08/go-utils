// Package mlkem implementa encapsulamiento de claves poscuántico puro ML-KEM (FIPS 203)
// en sus niveles ML-KEM-768 (recomendado) y ML-KEM-1024.
//
// ML-KEM negocia una clave compartida (sharedKey) de 32 bytes que puedes usar directamente
// con crypto/aesgcm u otro cifrado simétrico. Si buscas cifrado de mensajes todo-en-uno
// estándar e híbrido (X25519 + ML-KEM-768 + AES-256-GCM), utiliza el paquete crypto/hpke.
package mlkem

import (
	"crypto/mlkem"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
)

const (
	pemTypePrivate768  = "ML-KEM-768 PRIVATE KEY"
	pemTypePublic768   = "ML-KEM-768 PUBLIC KEY"
	pemTypePrivate1024 = "ML-KEM-1024 PRIVATE KEY"
	pemTypePublic1024  = "ML-KEM-1024 PUBLIC KEY"
)

var (
	ErrGenerateKey           = errors.New("mlkem: failed to generate key")
	ErrEncapsulateFailed     = errors.New("mlkem: encapsulate failed")
	ErrDecapsulateFailed     = errors.New("mlkem: decapsulate failed")
	ErrPrivateKeyNotFound    = errors.New("mlkem: private key not found")
	ErrPublicKeyNotFound     = errors.New("mlkem: public key not found")
	ErrDecodePEMBlockPrivate = errors.New("mlkem: failed to decode PEM block containing private key")
	ErrDecodePEMBlockPublic  = errors.New("mlkem: failed to decode PEM block containing public key")
	ErrParsePrivateKey       = errors.New("mlkem: failed to parse private key")
	ErrParsePublicKey        = errors.New("mlkem: failed to parse public key")
)

// GenerateKey768 genera un nuevo par de llaves ML-KEM-768 (estándar recomendado).
func GenerateKey768() (*mlkem.DecapsulationKey768, error) {
	dk, err := mlkem.GenerateKey768()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrGenerateKey, err)
	}

	return dk, nil
}

// GenerateKey1024 genera un nuevo par de llaves ML-KEM-1024 (máximo nivel de seguridad).
func GenerateKey1024() (*mlkem.DecapsulationKey1024, error) {
	dk, err := mlkem.GenerateKey1024()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrGenerateKey, err)
	}

	return dk, nil
}

// Encapsulate768 genera una clave compartida de 32 bytes y su ciphertext ML-KEM-768 (1088 bytes).
func Encapsulate768(ek *mlkem.EncapsulationKey768) (sharedKey, ciphertext []byte, err error) {
	if ek == nil {
		return nil, nil, fmt.Errorf("%w: encapsulation key is nil", ErrEncapsulateFailed)
	}

	sharedKey, ciphertext = ek.Encapsulate()
	return sharedKey, ciphertext, nil
}

// Decapsulate768 recupera la clave compartida de 32 bytes a partir de un ciphertext ML-KEM-768 (1088 bytes).
func Decapsulate768(dk *mlkem.DecapsulationKey768, ciphertext []byte) ([]byte, error) {
	if dk == nil {
		return nil, fmt.Errorf("%w: decapsulation key is nil", ErrDecapsulateFailed)
	}

	sharedKey, err := dk.Decapsulate(ciphertext)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrDecapsulateFailed, err)
	}

	return sharedKey, nil
}

// Encapsulate1024 genera una clave compartida de 32 bytes y su ciphertext ML-KEM-1024 (1568 bytes).
func Encapsulate1024(ek *mlkem.EncapsulationKey1024) (sharedKey, ciphertext []byte, err error) {
	if ek == nil {
		return nil, nil, fmt.Errorf("%w: encapsulation key is nil", ErrEncapsulateFailed)
	}

	sharedKey, ciphertext = ek.Encapsulate()
	return sharedKey, ciphertext, nil
}

// Decapsulate1024 recupera la clave compartida de 32 bytes a partir de un ciphertext ML-KEM-1024 (1568 bytes).
func Decapsulate1024(dk *mlkem.DecapsulationKey1024, ciphertext []byte) ([]byte, error) {
	if dk == nil {
		return nil, fmt.Errorf("%w: decapsulation key is nil", ErrDecapsulateFailed)
	}

	sharedKey, err := dk.Decapsulate(ciphertext)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrDecapsulateFailed, err)
	}

	return sharedKey, nil
}

// EncodePrivateKey768ToPEM codifica una llave privada ML-KEM-768 (semilla de 64 bytes) en formato PEM.
func EncodePrivateKey768ToPEM(dk *mlkem.DecapsulationKey768) ([]byte, error) {
	if dk == nil {
		return nil, fmt.Errorf("%w: decapsulation key is nil", ErrParsePrivateKey)
	}

	return pem.EncodeToMemory(&pem.Block{
		Type:  pemTypePrivate768,
		Bytes: dk.Bytes(),
	}), nil
}

// EncodePublicKey768ToPEM codifica una llave pública ML-KEM-768 en formato PEM.
func EncodePublicKey768ToPEM(ek *mlkem.EncapsulationKey768) ([]byte, error) {
	if ek == nil {
		return nil, fmt.Errorf("%w: encapsulation key is nil", ErrParsePublicKey)
	}

	return pem.EncodeToMemory(&pem.Block{
		Type:  pemTypePublic768,
		Bytes: ek.Bytes(),
	}), nil
}

// ParsePrivateKey768FromPEM parsea una llave privada ML-KEM-768 desde formato PEM.
func ParsePrivateKey768FromPEM(pemData []byte) (*mlkem.DecapsulationKey768, error) {
	block, _ := pem.Decode(pemData)
	if block == nil || block.Type != pemTypePrivate768 {
		return nil, ErrDecodePEMBlockPrivate
	}

	dk, err := mlkem.NewDecapsulationKey768(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrParsePrivateKey, err)
	}

	return dk, nil
}

// ParsePublicKey768FromPEM parsea una llave pública ML-KEM-768 desde formato PEM.
func ParsePublicKey768FromPEM(pemData []byte) (*mlkem.EncapsulationKey768, error) {
	block, _ := pem.Decode(pemData)
	if block == nil || block.Type != pemTypePublic768 {
		return nil, ErrDecodePEMBlockPublic
	}

	ek, err := mlkem.NewEncapsulationKey768(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrParsePublicKey, err)
	}

	return ek, nil
}

// ParsePrivateKey768FromPEMFile lee un archivo PEM y parsea una llave privada ML-KEM-768.
func ParsePrivateKey768FromPEMFile(path string) (*mlkem.DecapsulationKey768, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrPrivateKeyNotFound, err)
	}

	return ParsePrivateKey768FromPEM(data)
}

// ParsePublicKey768FromPEMFile lee un archivo PEM y parsea una llave pública ML-KEM-768.
func ParsePublicKey768FromPEMFile(path string) (*mlkem.EncapsulationKey768, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrPublicKeyNotFound, err)
	}

	return ParsePublicKey768FromPEM(data)
}

// EncodePrivateKey1024ToPEM codifica una llave privada ML-KEM-1024 (semilla de 64 bytes) en formato PEM.
func EncodePrivateKey1024ToPEM(dk *mlkem.DecapsulationKey1024) ([]byte, error) {
	if dk == nil {
		return nil, fmt.Errorf("%w: decapsulation key is nil", ErrParsePrivateKey)
	}

	return pem.EncodeToMemory(&pem.Block{
		Type:  pemTypePrivate1024,
		Bytes: dk.Bytes(),
	}), nil
}

// EncodePublicKey1024ToPEM codifica una llave pública ML-KEM-1024 en formato PEM.
func EncodePublicKey1024ToPEM(ek *mlkem.EncapsulationKey1024) ([]byte, error) {
	if ek == nil {
		return nil, fmt.Errorf("%w: encapsulation key is nil", ErrParsePublicKey)
	}

	return pem.EncodeToMemory(&pem.Block{
		Type:  pemTypePublic1024,
		Bytes: ek.Bytes(),
	}), nil
}

// ParsePrivateKey1024FromPEM parsea una llave privada ML-KEM-1024 desde formato PEM.
func ParsePrivateKey1024FromPEM(pemData []byte) (*mlkem.DecapsulationKey1024, error) {
	block, _ := pem.Decode(pemData)
	if block == nil || block.Type != pemTypePrivate1024 {
		return nil, ErrDecodePEMBlockPrivate
	}

	dk, err := mlkem.NewDecapsulationKey1024(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrParsePrivateKey, err)
	}

	return dk, nil
}

// ParsePublicKey1024FromPEM parsea una llave pública ML-KEM-1024 desde formato PEM.
func ParsePublicKey1024FromPEM(pemData []byte) (*mlkem.EncapsulationKey1024, error) {
	block, _ := pem.Decode(pemData)
	if block == nil || block.Type != pemTypePublic1024 {
		return nil, ErrDecodePEMBlockPublic
	}

	ek, err := mlkem.NewEncapsulationKey1024(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrParsePublicKey, err)
	}

	return ek, nil
}

// ParsePrivateKey1024FromPEMFile lee un archivo PEM y parsea una llave privada ML-KEM-1024.
func ParsePrivateKey1024FromPEMFile(path string) (*mlkem.DecapsulationKey1024, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrPrivateKeyNotFound, err)
	}

	return ParsePrivateKey1024FromPEM(data)
}

// ParsePublicKey1024FromPEMFile lee un archivo PEM y parsea una llave pública ML-KEM-1024.
func ParsePublicKey1024FromPEMFile(path string) (*mlkem.EncapsulationKey1024, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrPublicKeyNotFound, err)
	}

	return ParsePublicKey1024FromPEM(data)
}
