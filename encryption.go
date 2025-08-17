package external_embed

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"io"
	"time"

	"golang.org/x/crypto/pbkdf2"
)

// EncryptionConfig holds configuration for encryption
type EncryptionConfig struct {
	Algorithm      string
	KeySize        int
	SaltSize       int
	Iterations     int
	UseCompression bool
}

// DefaultEncryptionConfig returns the default encryption configuration
func DefaultEncryptionConfig() *EncryptionConfig {
	return &EncryptionConfig{
		Algorithm:      "AES-256-GCM",
		KeySize:        32, // 256 bits
		SaltSize:       32,
		Iterations:     100000, // PBKDF2 iterations
		UseCompression: true,
	}
}

// EncryptedAsset represents an encrypted asset with metadata
type EncryptedAsset struct {
	Algorithm     string
	Salt          []byte
	Nonce         []byte
	EncryptedData []byte
	Tag           []byte
	Compressed    bool
	OriginalSize  int64
}

// EncryptionResult holds the result of encryption operations
type EncryptionResult struct {
	OriginalSize  int64
	EncryptedSize int64
	Overhead      int64
	TimeTaken     int64 // nanoseconds
	Error         error
}

// EncryptData encrypts data using the specified password and configuration
func EncryptData(data []byte, password string, config *EncryptionConfig) (*EncryptedAsset, error) {
	if config == nil {
		config = DefaultEncryptionConfig()
	}

	// Generate salt for PBKDF2
	salt := make([]byte, config.SaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}

	// Derive key from password using PBKDF2
	key := pbkdf2.Key([]byte(password), salt, config.Iterations, config.KeySize, sha512.New)

	// Create cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	// Generate nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Encrypt data
	encryptedData := gcm.Seal(nil, nonce, data, nil)

	// Extract tag (last 16 bytes for GCM)
	tag := encryptedData[len(encryptedData)-gcm.Overhead():]
	encryptedData = encryptedData[:len(encryptedData)-gcm.Overhead()]

	return &EncryptedAsset{
		Algorithm:     config.Algorithm,
		Salt:          salt,
		Nonce:         nonce,
		EncryptedData: encryptedData,
		Tag:           tag,
		Compressed:    false, // Will be set by caller if compression is used
		OriginalSize:  int64(len(data)),
	}, nil
}

// DecryptData decrypts data using the specified password
func DecryptData(encryptedAsset *EncryptedAsset, password string) ([]byte, error) {
	// Derive key from password using PBKDF2
	key := pbkdf2.Key([]byte(password), encryptedAsset.Salt, 100000, 32, sha512.New)

	// Create cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	// Combine encrypted data and tag
	ciphertext := append(encryptedAsset.EncryptedData, encryptedAsset.Tag...)

	// Decrypt data
	decryptedData, err := gcm.Open(nil, encryptedAsset.Nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %w", err)
	}

	return decryptedData, nil
}

// GenerateKey generates a random encryption key
func GenerateKey(keySize int) ([]byte, error) {
	if keySize <= 0 {
		keySize = 32 // Default to 256 bits
	}

	key := make([]byte, keySize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("failed to generate key: %w", err)
	}

	return key, nil
}

// GenerateEncryptionKeyPair generates a random key pair for asymmetric encryption
func GenerateEncryptionKeyPair() ([]byte, []byte, error) {
	// For now, we'll generate two random keys
	// In a real implementation, this would generate RSA or ECDSA key pairs
	privateKey, err := GenerateKey(32)
	if err != nil {
		return nil, nil, err
	}

	publicKey, err := GenerateKey(32)
	if err != nil {
		return nil, nil, err
	}

	return privateKey, publicKey, nil
}

// HashPassword creates a secure hash of a password
func HashPassword(password string, salt []byte) []byte {
	if salt == nil {
		salt = make([]byte, 32)
		io.ReadFull(rand.Reader, salt)
	}

	hash := pbkdf2.Key([]byte(password), salt, 100000, 32, sha256.New)
	return hash
}

// VerifyPassword verifies a password against a hash
func VerifyPassword(password string, salt []byte, hash []byte) bool {
	computedHash := HashPassword(password, salt)
	return bytes.Equal(computedHash, hash)
}

// EncryptWithKey encrypts data using a pre-generated key
func EncryptWithKey(data []byte, key []byte) (*EncryptedAsset, error) {
	config := DefaultEncryptionConfig()

	// Generate salt
	salt := make([]byte, config.SaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}

	// Create cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	// Generate nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Encrypt data
	encryptedData := gcm.Seal(nil, nonce, data, nil)

	// Extract tag
	tag := encryptedData[len(encryptedData)-gcm.Overhead():]
	encryptedData = encryptedData[:len(encryptedData)-gcm.Overhead()]

	return &EncryptedAsset{
		Algorithm:     config.Algorithm,
		Salt:          salt,
		Nonce:         nonce,
		EncryptedData: encryptedData,
		Tag:           tag,
		Compressed:    false,
		OriginalSize:  int64(len(data)),
	}, nil
}

// DecryptWithKey decrypts data using a pre-generated key
func DecryptWithKey(encryptedAsset *EncryptedAsset, key []byte) ([]byte, error) {
	// Create cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	// Combine encrypted data and tag
	ciphertext := append(encryptedAsset.EncryptedData, encryptedAsset.Tag...)

	// Decrypt data
	decryptedData, err := gcm.Open(nil, encryptedAsset.Nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %w", err)
	}

	return decryptedData, nil
}

// GetEncryptedSize returns the total size of the encrypted asset
func (ea *EncryptedAsset) GetEncryptedSize() int64 {
	return int64(len(ea.Salt) + len(ea.Nonce) + len(ea.EncryptedData) + len(ea.Tag))
}

// GetOverhead returns the encryption overhead in bytes
func (ea *EncryptedAsset) GetOverhead() int64 {
	return ea.GetEncryptedSize() - ea.OriginalSize
}

// GetOverheadPercentage returns the encryption overhead as a percentage
func (ea *EncryptedAsset) GetOverheadPercentage() float64 {
	if ea.OriginalSize == 0 {
		return 0
	}
	return float64(ea.GetOverhead()) / float64(ea.OriginalSize) * 100
}

// IsEncrypted returns true if the asset is encrypted
func (ea *EncryptedAsset) IsEncrypted() bool {
	return len(ea.EncryptedData) > 0 && len(ea.Tag) > 0
}

// ExportKey exports the key in base64 format
func ExportKey(key []byte) string {
	return base64.StdEncoding.EncodeToString(key)
}

// ImportKey imports a key from base64 format
func ImportKey(keyStr string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(keyStr)
}

// BenchmarkEncryption benchmarks encryption performance on the given data
func BenchmarkEncryption(data []byte, password string) *EncryptionResult {
	config := DefaultEncryptionConfig()

	start := time.Now().UnixNano()
	encryptedAsset, err := EncryptData(data, password, config)
	end := time.Now().UnixNano()

	if err != nil {
		return &EncryptionResult{Error: err}
	}

	return &EncryptionResult{
		OriginalSize:  encryptedAsset.OriginalSize,
		EncryptedSize: encryptedAsset.GetEncryptedSize(),
		Overhead:      encryptedAsset.GetOverhead(),
		TimeTaken:     end - start,
		Error:         nil,
	}
}
