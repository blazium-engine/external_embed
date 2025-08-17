package external_embed

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"time"
)

// IntegrityConfig holds configuration for integrity checking
type IntegrityConfig struct {
	Algorithm           string
	ChecksumSize        int
	VerifyOnLoad        bool
	VerifyOnRead        bool
	RecoveryMode        bool
	MaxRecoveryAttempts int
}

// DefaultIntegrityConfig returns the default integrity configuration
func DefaultIntegrityConfig() *IntegrityConfig {
	return &IntegrityConfig{
		Algorithm:           "SHA-256",
		ChecksumSize:        32, // SHA-256 produces 32 bytes
		VerifyOnLoad:        true,
		VerifyOnRead:        false, // Can be expensive for large files
		RecoveryMode:        false,
		MaxRecoveryAttempts: 3,
	}
}

// Checksum represents a file checksum with metadata
type Checksum struct {
	Algorithm string
	Hash      []byte
	Timestamp time.Time
	FileSize  int64
	FilePath  string
}

// IntegrityResult holds the result of integrity operations
type IntegrityResult struct {
	Valid            bool
	Checksum         []byte
	ExpectedHash     []byte
	ActualHash       []byte
	FileSize         int64
	TimeTaken        int64 // nanoseconds
	Error            error
	RecoveryAttempts int
}

// PackageIntegrity represents the integrity information for an entire package
type PackageIntegrity struct {
	PackageHash []byte
	AssetHashes map[string]*Checksum
	Timestamp   time.Time
	Version     string
	Algorithm   string
}

// CalculateChecksum calculates the checksum for the given data
func CalculateChecksum(data []byte, algorithm string) (*Checksum, error) {
	var h hash.Hash

	switch algorithm {
	case "SHA-256":
		h = sha256.New()
	default:
		return nil, fmt.Errorf("unsupported hash algorithm: %s", algorithm)
	}

	if _, err := h.Write(data); err != nil {
		return nil, fmt.Errorf("failed to write data to hash: %w", err)
	}

	hash := h.Sum(nil)

	return &Checksum{
		Algorithm: algorithm,
		Hash:      hash,
		Timestamp: time.Now(),
		FileSize:  int64(len(data)),
		FilePath:  "",
	}, nil
}

// CalculateChecksumFromReader calculates checksum from an io.Reader
func CalculateChecksumFromReader(reader io.Reader, algorithm string) (*Checksum, error) {
	var h hash.Hash

	switch algorithm {
	case "SHA-256":
		h = sha256.New()
	default:
		return nil, fmt.Errorf("unsupported hash algorithm: %s", algorithm)
	}

	// Copy data to hash
	written, err := io.Copy(h, reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read data: %w", err)
	}

	hash := h.Sum(nil)

	return &Checksum{
		Algorithm: algorithm,
		Hash:      hash,
		Timestamp: time.Now(),
		FileSize:  written,
		FilePath:  "",
	}, nil
}

// VerifyChecksum verifies that data matches the expected checksum
func VerifyChecksum(data []byte, expectedChecksum *Checksum) *IntegrityResult {
	start := time.Now().UnixNano()

	actualChecksum, err := CalculateChecksum(data, expectedChecksum.Algorithm)
	if err != nil {
		return &IntegrityResult{
			Valid:     false,
			Error:     err,
			TimeTaken: time.Now().UnixNano() - start,
		}
	}

	valid := bytes.Equal(actualChecksum.Hash, expectedChecksum.Hash)

	return &IntegrityResult{
		Valid:        valid,
		Checksum:     actualChecksum.Hash,
		ExpectedHash: expectedChecksum.Hash,
		ActualHash:   actualChecksum.Hash,
		FileSize:     actualChecksum.FileSize,
		TimeTaken:    time.Now().UnixNano() - start,
		Error:        nil,
	}
}

// VerifyChecksumFromReader verifies checksum from an io.Reader
func VerifyChecksumFromReader(reader io.Reader, expectedChecksum *Checksum) *IntegrityResult {
	start := time.Now().UnixNano()

	actualChecksum, err := CalculateChecksumFromReader(reader, expectedChecksum.Algorithm)
	if err != nil {
		return &IntegrityResult{
			Valid:     false,
			Error:     err,
			TimeTaken: time.Now().UnixNano() - start,
		}
	}

	valid := bytes.Equal(actualChecksum.Hash, expectedChecksum.Hash)

	return &IntegrityResult{
		Valid:        valid,
		Checksum:     actualChecksum.Hash,
		ExpectedHash: expectedChecksum.Hash,
		ActualHash:   actualChecksum.Hash,
		FileSize:     actualChecksum.FileSize,
		TimeTaken:    time.Now().UnixNano() - start,
		Error:        nil,
	}
}

// CreatePackageIntegrity creates integrity information for an entire package
func CreatePackageIntegrity(assets map[string]*Asset, algorithm string) (*PackageIntegrity, error) {
	assetHashes := make(map[string]*Checksum)

	// Calculate checksums for all assets
	for path, asset := range assets {
		if asset.DirFlag {
			continue // Skip directories
		}

		checksum, err := CalculateChecksum(asset.Data, algorithm)
		if err != nil {
			return nil, fmt.Errorf("failed to calculate checksum for %s: %w", path, err)
		}

		checksum.FilePath = path
		assetHashes[path] = checksum
	}

	// Create package-level hash by concatenating all asset hashes
	var packageData []byte
	for path, checksum := range assetHashes {
		packageData = append(packageData, []byte(path)...)
		packageData = append(packageData, checksum.Hash...)
	}

	packageChecksum, err := CalculateChecksum(packageData, algorithm)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate package checksum: %w", err)
	}

	return &PackageIntegrity{
		PackageHash: packageChecksum.Hash,
		AssetHashes: assetHashes,
		Timestamp:   time.Now(),
		Version:     "1.0",
		Algorithm:   algorithm,
	}, nil
}

// VerifyPackageIntegrity verifies the integrity of an entire package
func VerifyPackageIntegrity(assets map[string]*Asset, integrity *PackageIntegrity) *IntegrityResult {
	start := time.Now().UnixNano()

	// Recreate package integrity
	recreatedIntegrity, err := CreatePackageIntegrity(assets, integrity.Algorithm)
	if err != nil {
		return &IntegrityResult{
			Valid:     false,
			Error:     err,
			TimeTaken: time.Now().UnixNano() - start,
		}
	}

	// Verify package hash
	packageValid := bytes.Equal(recreatedIntegrity.PackageHash, integrity.PackageHash)

	// Verify individual asset hashes
	assetErrors := make([]string, 0)
	for path, expectedChecksum := range integrity.AssetHashes {
		asset, exists := assets[path]
		if !exists {
			assetErrors = append(assetErrors, fmt.Sprintf("asset %s not found", path))
			continue
		}

		if asset.DirFlag {
			continue // Skip directories
		}

		actualChecksum, err := CalculateChecksum(asset.Data, integrity.Algorithm)
		if err != nil {
			assetErrors = append(assetErrors, fmt.Sprintf("failed to calculate checksum for %s: %v", path, err))
			continue
		}

		if !bytes.Equal(actualChecksum.Hash, expectedChecksum.Hash) {
			assetErrors = append(assetErrors, fmt.Sprintf("checksum mismatch for %s", path))
		}
	}

	valid := packageValid && len(assetErrors) == 0

	var errorMsg error
	if len(assetErrors) > 0 {
		errorMsg = fmt.Errorf("integrity verification failed: %v", assetErrors)
	}

	return &IntegrityResult{
		Valid:        valid,
		Checksum:     recreatedIntegrity.PackageHash,
		ExpectedHash: integrity.PackageHash,
		ActualHash:   recreatedIntegrity.PackageHash,
		FileSize:     0, // Package-level
		TimeTaken:    time.Now().UnixNano() - start,
		Error:        errorMsg,
	}
}

// DetectCorruption detects corruption in package data
func DetectCorruption(assets map[string]*Asset, integrity *PackageIntegrity) ([]string, error) {
	corruptedFiles := make([]string, 0)

	for path, expectedChecksum := range integrity.AssetHashes {
		asset, exists := assets[path]
		if !exists {
			corruptedFiles = append(corruptedFiles, fmt.Sprintf("missing: %s", path))
			continue
		}

		if asset.DirFlag {
			continue // Skip directories
		}

		actualChecksum, err := CalculateChecksum(asset.Data, integrity.Algorithm)
		if err != nil {
			corruptedFiles = append(corruptedFiles, fmt.Sprintf("checksum error: %s (%v)", path, err))
			continue
		}

		if !bytes.Equal(actualChecksum.Hash, expectedChecksum.Hash) {
			corruptedFiles = append(corruptedFiles, fmt.Sprintf("corrupted: %s", path))
		}
	}

	return corruptedFiles, nil
}

// AttemptRecovery attempts to recover corrupted data
func AttemptRecovery(assets map[string]*Asset, integrity *PackageIntegrity, config *IntegrityConfig) (map[string][]byte, error) {
	if !config.RecoveryMode {
		return nil, fmt.Errorf("recovery mode not enabled")
	}

	recoveredData := make(map[string][]byte)

	for path, expectedChecksum := range integrity.AssetHashes {
		asset, exists := assets[path]
		if !exists || asset.DirFlag {
			continue
		}

		// Check if file is corrupted
		actualChecksum, err := CalculateChecksum(asset.Data, integrity.Algorithm)
		if err != nil {
			continue
		}

		if bytes.Equal(actualChecksum.Hash, expectedChecksum.Hash) {
			continue // File is not corrupted
		}

		// Attempt recovery (for now, just return the corrupted data)
		// In a real implementation, this could involve:
		// - Reed-Solomon error correction
		// - Parity bits
		// - Multiple copies of data
		// - Network retrieval of correct data

		recoveredData[path] = asset.Data
	}

	return recoveredData, nil
}

// GetChecksumString returns the checksum as a hex string
func (c *Checksum) GetChecksumString() string {
	return hex.EncodeToString(c.Hash)
}

// GetChecksumString returns the checksum as a hex string
func (ir *IntegrityResult) GetChecksumString() string {
	return hex.EncodeToString(ir.Checksum)
}

// GetExpectedHashString returns the expected hash as a hex string
func (ir *IntegrityResult) GetExpectedHashString() string {
	return hex.EncodeToString(ir.ExpectedHash)
}

// GetActualHashString returns the actual hash as a hex string
func (ir *IntegrityResult) GetActualHashString() string {
	return hex.EncodeToString(ir.ActualHash)
}

// IsValid returns true if the integrity check passed
func (ir *IntegrityResult) IsValid() bool {
	return ir.Valid && ir.Error == nil
}

// GetCorruptionPercentage returns the percentage of corrupted data
func (pi *PackageIntegrity) GetCorruptionPercentage(assets map[string]*Asset) float64 {
	totalAssets := 0
	corruptedAssets := 0

	for path, expectedChecksum := range pi.AssetHashes {
		asset, exists := assets[path]
		if !exists || asset.DirFlag {
			continue
		}

		totalAssets++

		actualChecksum, err := CalculateChecksum(asset.Data, pi.Algorithm)
		if err != nil {
			corruptedAssets++
			continue
		}

		if !bytes.Equal(actualChecksum.Hash, expectedChecksum.Hash) {
			corruptedAssets++
		}
	}

	if totalAssets == 0 {
		return 0
	}

	return float64(corruptedAssets) / float64(totalAssets) * 100
}
