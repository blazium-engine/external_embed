package external_embed

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"
	"time"
)

// SigningAlgorithm represents the type of signing algorithm to use
type SigningAlgorithm int

const (
	SigningRSA SigningAlgorithm = iota
	SigningECDSA
)

// SigningConfig holds configuration for digital signing
type SigningConfig struct {
	Algorithm        SigningAlgorithm
	KeySize          int
	HashAlgorithm    crypto.Hash
	IncludeTimestamp bool
	IncludeVersion   bool
}

// DefaultSigningConfig returns the default signing configuration
func DefaultSigningConfig() *SigningConfig {
	return &SigningConfig{
		Algorithm:        SigningRSA,
		KeySize:          2048, // RSA key size
		HashAlgorithm:    crypto.SHA256,
		IncludeTimestamp: true,
		IncludeVersion:   true,
	}
}

// KeyPair represents a public/private key pair
type KeyPair struct {
	PrivateKey []byte
	PublicKey  []byte
	Algorithm  SigningAlgorithm
	KeySize    int
	Created    time.Time
}

// Signature represents a digital signature with metadata
type Signature struct {
	Algorithm     SigningAlgorithm
	HashAlgorithm crypto.Hash
	Signature     []byte
	PublicKey     []byte
	Timestamp     time.Time
	Version       string
	PackageHash   []byte
}

// SigningResult holds the result of signing operations
type SigningResult struct {
	Signature *Signature
	TimeTaken int64 // nanoseconds
	Error     error
}

// VerificationResult holds the result of signature verification
type VerificationResult struct {
	Valid     bool
	TimeTaken int64 // nanoseconds
	Error     error
	Details   string
}

// GenerateKeyPair generates a new public/private key pair
func GenerateKeyPair(config *SigningConfig) (*KeyPair, error) {
	if config == nil {
		config = DefaultSigningConfig()
	}

	var privateKey []byte
	var publicKey []byte
	var err error

	switch config.Algorithm {
	case SigningRSA:
		privateKey, publicKey, err = generateRSAKeyPair(config.KeySize)
	case SigningECDSA:
		privateKey, publicKey, err = generateECDSAKeyPair(config.KeySize)
	default:
		return nil, fmt.Errorf("unsupported signing algorithm: %d", config.Algorithm)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}

	return &KeyPair{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Algorithm:  config.Algorithm,
		KeySize:    config.KeySize,
		Created:    time.Now(),
	}, nil
}

// generateRSAKeyPair generates an RSA key pair
func generateRSAKeyPair(keySize int) ([]byte, []byte, error) {
	if keySize < 2048 {
		keySize = 2048 // Minimum recommended RSA key size
	}

	privateKey, err := rsa.GenerateKey(rand.Reader, keySize)
	if err != nil {
		return nil, nil, err
	}

	// Encode private key
	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}
	privateKeyBytes := pem.EncodeToMemory(privateKeyPEM)

	// Encode public key
	publicKeyPEM := &pem.Block{
		Type:  "RSA PUBLIC KEY",
		Bytes: x509.MarshalPKCS1PublicKey(&privateKey.PublicKey),
	}
	publicKeyBytes := pem.EncodeToMemory(publicKeyPEM)

	return privateKeyBytes, publicKeyBytes, nil
}

// generateECDSAKeyPair generates an ECDSA key pair
func generateECDSAKeyPair(keySize int) ([]byte, []byte, error) {
	var curve elliptic.Curve

	switch keySize {
	case 256:
		curve = elliptic.P256()
	case 384:
		curve = elliptic.P384()
	case 521:
		curve = elliptic.P521()
	default:
		curve = elliptic.P256() // Default to P-256
	}

	privateKey, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		return nil, nil, err
	}

	// Encode private key
	privateKeyBytes, err := x509.MarshalECPrivateKey(privateKey)
	if err != nil {
		return nil, nil, err
	}

	privateKeyPEM := &pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: privateKeyBytes,
	}
	privateKeyPEMBytes := pem.EncodeToMemory(privateKeyPEM)

	// Encode public key
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return nil, nil, err
	}

	publicKeyPEM := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	}
	publicKeyPEMBytes := pem.EncodeToMemory(publicKeyPEM)

	return privateKeyPEMBytes, publicKeyPEMBytes, nil
}

// SignPackage signs a package using the private key
func SignPackage(packageHash []byte, privateKey []byte, config *SigningConfig) (*Signature, error) {
	if config == nil {
		config = DefaultSigningConfig()
	}

	var signature []byte
	var err error

	switch config.Algorithm {
	case SigningRSA:
		signature, err = signWithRSA(packageHash, privateKey, config.HashAlgorithm)
	case SigningECDSA:
		signature, err = signWithECDSA(packageHash, privateKey, config.HashAlgorithm)
	default:
		return nil, fmt.Errorf("unsupported signing algorithm: %d", config.Algorithm)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to sign package: %w", err)
	}

	// Extract public key from private key for verification
	publicKey, err := extractPublicKey(privateKey, config.Algorithm)
	if err != nil {
		return nil, fmt.Errorf("failed to extract public key: %w", err)
	}

	return &Signature{
		Algorithm:     config.Algorithm,
		HashAlgorithm: config.HashAlgorithm,
		Signature:     signature,
		PublicKey:     publicKey,
		Timestamp:     time.Now(),
		Version:       "1.0",
		PackageHash:   packageHash,
	}, nil
}

// signWithRSA signs data using RSA
func signWithRSA(data []byte, privateKeyPEM []byte, hashAlgorithm crypto.Hash) ([]byte, error) {
	block, _ := pem.Decode(privateKeyPEM)
	if block == nil {
		return nil, fmt.Errorf("failed to decode private key PEM")
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse RSA private key: %w", err)
	}

	hash := hashAlgorithm.New()
	hash.Write(data)
	hashed := hash.Sum(nil)

	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, hashAlgorithm, hashed)
	if err != nil {
		return nil, fmt.Errorf("failed to sign with RSA: %w", err)
	}

	return signature, nil
}

// signWithECDSA signs data using ECDSA
func signWithECDSA(data []byte, privateKeyPEM []byte, hashAlgorithm crypto.Hash) ([]byte, error) {
	block, _ := pem.Decode(privateKeyPEM)
	if block == nil {
		return nil, fmt.Errorf("failed to decode private key PEM")
	}

	privateKey, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse ECDSA private key: %w", err)
	}

	hash := hashAlgorithm.New()
	hash.Write(data)
	hashed := hash.Sum(nil)

	r, s, err := ecdsa.Sign(rand.Reader, privateKey, hashed)
	if err != nil {
		return nil, fmt.Errorf("failed to sign with ECDSA: %w", err)
	}

	// For simplicity, concatenate R and S as big-endian bytes
	// In a production system, you'd want proper ASN.1 encoding
	rBytes := r.Bytes()
	sBytes := s.Bytes()

	// Pad to ensure consistent length
	if len(rBytes) < 32 {
		rBytes = append(make([]byte, 32-len(rBytes)), rBytes...)
	}
	if len(sBytes) < 32 {
		sBytes = append(make([]byte, 32-len(sBytes)), sBytes...)
	}

	signature := append(rBytes, sBytes...)
	return signature, nil
}

// extractPublicKey extracts the public key from a private key
func extractPublicKey(privateKeyPEM []byte, algorithm SigningAlgorithm) ([]byte, error) {
	block, _ := pem.Decode(privateKeyPEM)
	if block == nil {
		return nil, fmt.Errorf("failed to decode private key PEM")
	}

	switch algorithm {
	case SigningRSA:
		privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse RSA private key: %w", err)
		}

		publicKeyPEM := &pem.Block{
			Type:  "RSA PUBLIC KEY",
			Bytes: x509.MarshalPKCS1PublicKey(&privateKey.PublicKey),
		}
		return pem.EncodeToMemory(publicKeyPEM), nil

	case SigningECDSA:
		privateKey, err := x509.ParseECPrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse ECDSA private key: %w", err)
		}

		publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal ECDSA public key: %w", err)
		}

		publicKeyPEM := &pem.Block{
			Type:  "PUBLIC KEY",
			Bytes: publicKeyBytes,
		}
		return pem.EncodeToMemory(publicKeyPEM), nil

	default:
		return nil, fmt.Errorf("unsupported algorithm: %d", algorithm)
	}
}

// VerifySignature verifies a package signature using the public key
func VerifySignature(packageHash []byte, signature *Signature) *VerificationResult {
	start := time.Now().UnixNano()

	var valid bool
	var err error

	switch signature.Algorithm {
	case SigningRSA:
		valid, err = verifyRSASignature(packageHash, signature)
	case SigningECDSA:
		valid, err = verifyECDSASignature(packageHash, signature)
	default:
		return &VerificationResult{
			Valid:     false,
			TimeTaken: time.Now().UnixNano() - start,
			Error:     fmt.Errorf("unsupported signing algorithm: %d", signature.Algorithm),
			Details:   "Unsupported algorithm",
		}
	}

	end := time.Now().UnixNano()

	if err != nil {
		return &VerificationResult{
			Valid:     false,
			TimeTaken: end - start,
			Error:     err,
			Details:   "Verification failed",
		}
	}

	return &VerificationResult{
		Valid:     valid,
		TimeTaken: end - start,
		Error:     nil,
		Details:   "Signature verified successfully",
	}
}

// verifyRSASignature verifies an RSA signature
func verifyRSASignature(data []byte, signature *Signature) (bool, error) {
	block, _ := pem.Decode(signature.PublicKey)
	if block == nil {
		return false, fmt.Errorf("failed to decode public key PEM")
	}

	publicKey, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		return false, fmt.Errorf("failed to parse RSA public key: %w", err)
	}

	hash := signature.HashAlgorithm.New()
	hash.Write(data)
	hashed := hash.Sum(nil)

	err = rsa.VerifyPKCS1v15(publicKey, signature.HashAlgorithm, hashed, signature.Signature)
	if err != nil {
		return false, nil // Signature is invalid, but not an error
	}

	return true, nil
}

// verifyECDSASignature verifies an ECDSA signature
func verifyECDSASignature(data []byte, signature *Signature) (bool, error) {
	block, _ := pem.Decode(signature.PublicKey)
	if block == nil {
		return false, fmt.Errorf("failed to decode public key PEM")
	}

	publicKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return false, fmt.Errorf("failed to parse ECDSA public key: %w", err)
	}

	ecdsaPublicKey, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return false, fmt.Errorf("public key is not ECDSA")
	}

	hash := signature.HashAlgorithm.New()
	hash.Write(data)
	hashed := hash.Sum(nil)

	// Parse signature (assuming 64-byte concatenated R and S)
	if len(signature.Signature) != 64 {
		return false, fmt.Errorf("invalid signature length: expected 64 bytes, got %d", len(signature.Signature))
	}

	rBytes := signature.Signature[:32]
	sBytes := signature.Signature[32:]

	r := new(big.Int).SetBytes(rBytes)
	s := new(big.Int).SetBytes(sBytes)

	valid := ecdsa.Verify(ecdsaPublicKey, hashed, r, s)
	return valid, nil
}

// ExportKeyPair exports a key pair to base64 strings
func ExportKeyPair(keyPair *KeyPair) (string, string, error) {
	privateKeyStr := base64.StdEncoding.EncodeToString(keyPair.PrivateKey)
	publicKeyStr := base64.StdEncoding.EncodeToString(keyPair.PublicKey)
	return privateKeyStr, publicKeyStr, nil
}

// ImportKeyPair imports a key pair from base64 strings
func ImportKeyPair(privateKeyStr, publicKeyStr string, algorithm SigningAlgorithm, keySize int) (*KeyPair, error) {
	privateKey, err := base64.StdEncoding.DecodeString(privateKeyStr)
	if err != nil {
		return nil, fmt.Errorf("failed to decode private key: %w", err)
	}

	publicKey, err := base64.StdEncoding.DecodeString(publicKeyStr)
	if err != nil {
		return nil, fmt.Errorf("failed to decode public key: %w", err)
	}

	return &KeyPair{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Algorithm:  algorithm,
		KeySize:    keySize,
		Created:    time.Now(),
	}, nil
}

// BenchmarkSigning benchmarks signing performance
func BenchmarkSigning(packageHash []byte, privateKey []byte, config *SigningConfig) *SigningResult {
	start := time.Now().UnixNano()

	signature, err := SignPackage(packageHash, privateKey, config)

	end := time.Now().UnixNano()

	return &SigningResult{
		Signature: signature,
		TimeTaken: end - start,
		Error:     err,
	}
}

// GetAlgorithmName returns the human-readable name for a signing algorithm
func GetAlgorithmName(algorithm SigningAlgorithm) string {
	switch algorithm {
	case SigningRSA:
		return "RSA"
	case SigningECDSA:
		return "ECDSA"
	default:
		return "Unknown"
	}
}

// IsValid returns true if the signature is valid
func (sr *SigningResult) IsValid() bool {
	return sr.Signature != nil && sr.Error == nil
}

// IsValid returns true if the verification passed
func (vr *VerificationResult) IsValid() bool {
	return vr.Valid && vr.Error == nil
}
