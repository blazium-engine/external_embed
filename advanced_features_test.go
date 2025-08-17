package external_embed

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// TestCompressionFeatures tests compression functionality
func TestCompressionFeatures(t *testing.T) {
	t.Run("Gzip Compression", func(t *testing.T) {
		testData := []byte("This is test data for compression testing. " +
			"It should be long enough to show compression benefits. " +
			"Repeating this text multiple times to increase size. " +
			"This is test data for compression testing. " +
			"It should be long enough to show compression benefits. " +
			"Repeating this text multiple times to increase size.")

		config := &CompressionConfig{
			Type:      CompressionGzip,
			Level:     6,
			Selective: true,
			MinSize:   100,
		}

		compressed, err := CompressData(testData, config)
		if err != nil {
			t.Fatalf("Failed to compress data: %v", err)
		}

		if !compressed.IsCompressed() {
			t.Error("Data should be compressed")
		}

		if compressed.GetCompressionRatio() >= 100 {
			t.Error("Compression should reduce size")
		}

		// Test decompression
		decompressed, err := DecompressData(compressed)
		if err != nil {
			t.Fatalf("Failed to decompress data: %v", err)
		}

		if !bytes.Equal(testData, decompressed) {
			t.Error("Decompressed data should match original")
		}

		t.Logf("Original size: %d, Compressed size: %d, Ratio: %.2f%%",
			compressed.OriginalSize, compressed.CompressedSize, compressed.GetCompressionRatio())
	})

	t.Run("Zstd Compression", func(t *testing.T) {
		testData := make([]byte, 1000)
		rand.Read(testData)

		config := &CompressionConfig{
			Type:      CompressionZstd,
			Level:     3,
			Selective: false,
		}

		compressed, err := CompressData(testData, config)
		if err != nil {
			t.Fatalf("Failed to compress data: %v", err)
		}

		decompressed, err := DecompressData(compressed)
		if err != nil {
			t.Fatalf("Failed to decompress data: %v", err)
		}

		if !bytes.Equal(testData, decompressed) {
			t.Error("Decompressed data should match original")
		}
	})

	t.Run("Compression Benchmarking", func(t *testing.T) {
		testData := make([]byte, 5000)
		rand.Read(testData)

		results := BenchmarkCompression(testData)

		for compType, result := range results {
			if result.Error != nil {
				t.Logf("Compression type %s failed: %v", GetCompressionTypeName(compType), result.Error)
				continue
			}

			t.Logf("Compression type %s: Original: %d, Compressed: %d, Ratio: %.2f%%, Time: %dns",
				GetCompressionTypeName(compType), result.OriginalSize, result.CompressedSize,
				result.CompressionRatio, result.TimeTaken)
		}
	})
}

// TestEncryptionFeatures tests encryption functionality
func TestEncryptionFeatures(t *testing.T) {
	t.Run("AES Encryption", func(t *testing.T) {
		testData := []byte("This is sensitive data that needs encryption")
		password := "testPassword123"

		config := DefaultEncryptionConfig()
		encrypted, err := EncryptData(testData, password, config)
		if err != nil {
			t.Fatalf("Failed to encrypt data: %v", err)
		}

		if !encrypted.IsEncrypted() {
			t.Error("Data should be encrypted")
		}

		// Test decryption
		decrypted, err := DecryptData(encrypted, password)
		if err != nil {
			t.Fatalf("Failed to decrypt data: %v", err)
		}

		if !bytes.Equal(testData, decrypted) {
			t.Error("Decrypted data should match original")
		}

		t.Logf("Original size: %d, Encrypted size: %d, Overhead: %.2f%%",
			encrypted.OriginalSize, encrypted.GetEncryptedSize(), encrypted.GetOverheadPercentage())
	})

	t.Run("Key Generation", func(t *testing.T) {
		key, err := GenerateKey(32)
		if err != nil {
			t.Fatalf("Failed to generate key: %v", err)
		}

		if len(key) != 32 {
			t.Errorf("Expected key length 32, got %d", len(key))
		}

		// Test key export/import
		keyStr := ExportKey(key)
		importedKey, err := ImportKey(keyStr)
		if err != nil {
			t.Fatalf("Failed to import key: %v", err)
		}

		if !bytes.Equal(key, importedKey) {
			t.Error("Imported key should match original")
		}
	})

	t.Run("Key Pair Generation", func(t *testing.T) {
		config := &SigningConfig{
			Algorithm:     SigningRSA,
			KeySize:       2048,
			HashAlgorithm: crypto.SHA256,
		}

		keyPair, err := GenerateKeyPair(config)
		if err != nil {
			t.Fatalf("Failed to generate key pair: %v", err)
		}

		if len(keyPair.PrivateKey) == 0 || len(keyPair.PublicKey) == 0 {
			t.Error("Generated keys should not be empty")
		}

		t.Logf("Generated key pair: Private: %d bytes, Public: %d bytes",
			len(keyPair.PrivateKey), len(keyPair.PublicKey))
	})
}

// TestIntegrityFeatures tests integrity checking functionality
func TestIntegrityFeatures(t *testing.T) {
	t.Run("Checksum Calculation", func(t *testing.T) {
		testData := []byte("Test data for checksum calculation")

		checksum, err := CalculateChecksum(testData, "SHA-256")
		if err != nil {
			t.Fatalf("Failed to calculate checksum: %v", err)
		}

		if len(checksum.Hash) != 32 {
			t.Errorf("Expected SHA-256 hash length 32, got %d", len(checksum.Hash))
		}

		t.Logf("Checksum: %s", checksum.GetChecksumString())
	})

	t.Run("Checksum Verification", func(t *testing.T) {
		testData := []byte("Test data for verification")

		checksum, err := CalculateChecksum(testData, "SHA-256")
		if err != nil {
			t.Fatalf("Failed to calculate checksum: %v", err)
		}

		result := VerifyChecksum(testData, checksum)
		if !result.IsValid() {
			t.Errorf("Checksum verification failed: %v", result.Error)
		}

		t.Logf("Verification time: %dns", result.TimeTaken)
	})

	t.Run("Package Integrity", func(t *testing.T) {
		// Create test assets
		assets := make(map[string]*Asset)
		assets["test1.txt"] = &Asset{
			Data:    []byte("Test file 1"),
			DirFlag: false,
		}
		assets["test2.txt"] = &Asset{
			Data:    []byte("Test file 2"),
			DirFlag: false,
		}

		integrity, err := CreatePackageIntegrity(assets, "SHA-256")
		if err != nil {
			t.Fatalf("Failed to create package integrity: %v", err)
		}

		if len(integrity.AssetHashes) != 2 {
			t.Errorf("Expected 2 asset hashes, got %d", len(integrity.AssetHashes))
		}

		// Verify integrity
		result := VerifyPackageIntegrity(assets, integrity)
		if !result.IsValid() {
			t.Errorf("Package integrity verification failed: %v", result.Error)
		}

		t.Logf("Package hash: %s", hex.EncodeToString(integrity.PackageHash))
	})
}

// TestSigningFeatures tests digital signing functionality
func TestSigningFeatures(t *testing.T) {
	t.Run("RSA Key Generation", func(t *testing.T) {
		config := &SigningConfig{
			Algorithm:     SigningRSA,
			KeySize:       2048,
			HashAlgorithm: crypto.SHA256,
		}

		keyPair, err := GenerateKeyPair(config)
		if err != nil {
			t.Fatalf("Failed to generate RSA key pair: %v", err)
		}

		if len(keyPair.PrivateKey) == 0 || len(keyPair.PublicKey) == 0 {
			t.Error("Generated keys should not be empty")
		}

		t.Logf("Generated RSA key pair: Private: %d bytes, Public: %d bytes",
			len(keyPair.PrivateKey), len(keyPair.PublicKey))
	})

	t.Run("Package Signing", func(t *testing.T) {
		config := &SigningConfig{
			Algorithm:     SigningRSA,
			KeySize:       2048,
			HashAlgorithm: crypto.SHA256,
		}

		keyPair, err := GenerateKeyPair(config)
		if err != nil {
			t.Fatalf("Failed to generate key pair: %v", err)
		}

		packageHash := []byte("test package hash")
		signature, err := SignPackage(packageHash, keyPair.PrivateKey, config)
		if err != nil {
			t.Fatalf("Failed to sign package: %v", err)
		}

		if signature == nil {
			t.Error("Signature should not be nil")
		}

		// Verify signature
		verificationResult := VerifySignature(packageHash, signature)
		if !verificationResult.IsValid() {
			t.Errorf("Signature verification failed: %v", verificationResult.Error)
		}

		t.Logf("Signature verification time: %dns", verificationResult.TimeTaken)
	})
}

// TestFilesystemFeatures tests filesystem enhancement features
func TestFilesystemFeatures(t *testing.T) {
	t.Run("Extended File Info", func(t *testing.T) {
		// Create a temporary file
		tempFile, err := os.CreateTemp("", "test_*")
		if err != nil {
			t.Fatalf("Failed to create temp file: %v", err)
		}
		defer os.Remove(tempFile.Name())
		defer tempFile.Close()

		// Write some data
		testData := []byte("Test file data")
		tempFile.Write(testData)

		config := DefaultFilesystemConfig()
		extInfo, err := GetExtendedFileInfo(tempFile.Name(), config)
		if err != nil {
			t.Fatalf("Failed to get extended file info: %v", err)
		}

		if extInfo.Name == "" {
			t.Error("File name should not be empty")
		}

		if extInfo.FileType != FileTypeRegular {
			t.Errorf("Expected file type Regular, got %s", GetFileTypeName(extInfo.FileType))
		}

		t.Logf("File info: %s, Type: %s, Size: %d, Mode: %v",
			extInfo.Name, GetFileTypeName(extInfo.FileType), extInfo.Size, extInfo.Mode)
	})

	t.Run("Symlink Operations", func(t *testing.T) {
		// Create a temporary directory
		tempDir, err := os.MkdirTemp("", "test_*")
		if err != nil {
			t.Fatalf("Failed to create temp directory: %v", err)
		}
		defer os.RemoveAll(tempDir)

		// Create a test file
		testFile := filepath.Join(tempDir, "test.txt")
		if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}

		// Create a symlink
		symlinkPath := filepath.Join(tempDir, "test_link")
		if err := CreateSymlink("test.txt", symlinkPath); err != nil {
			t.Fatalf("Failed to create symlink: %v", err)
		}

		// Check if it's a symlink
		if !IsSymlink(symlinkPath) {
			t.Error("Path should be a symlink")
		}

		// Get symlink target
		target, err := GetSymlinkTarget(symlinkPath)
		if err != nil {
			t.Fatalf("Failed to get symlink target: %v", err)
		}

		if target != "test.txt" {
			t.Errorf("Expected symlink target 'test.txt', got '%s'", target)
		}

		// Validate symlink
		if err := ValidateSymlink(symlinkPath); err != nil {
			t.Errorf("Symlink validation failed: %v", err)
		}

		t.Logf("Created symlink: %s -> %s", symlinkPath, target)
	})
}

// TestAdvancedFeaturesIntegration tests the integration of multiple advanced features
func TestAdvancedFeaturesIntegration(t *testing.T) {
	t.Run("Compression + Encryption + Integrity", func(t *testing.T) {
		testData := []byte("This is test data that will be compressed, encrypted, and integrity-checked")

		// Step 1: Compress
		compConfig := &CompressionConfig{
			Type:      CompressionGzip,
			Level:     6,
			Selective: false,
		}

		compressed, err := CompressData(testData, compConfig)
		if err != nil {
			t.Fatalf("Compression failed: %v", err)
		}

		// Step 2: Encrypt
		encConfig := DefaultEncryptionConfig()
		encrypted, err := EncryptData(compressed.Data, "testPassword", encConfig)
		if err != nil {
			t.Fatalf("Encryption failed: %v", err)
		}

		// Step 3: Calculate integrity
		checksum, err := CalculateChecksum(encrypted.EncryptedData, "SHA-256")
		if err != nil {
			t.Fatalf("Integrity check failed: %v", err)
		}

		// Step 4: Verify and decrypt
		decrypted, err := DecryptData(encrypted, "testPassword")
		if err != nil {
			t.Fatalf("Decryption failed: %v", err)
		}

		// Step 5: Decompress
		finalData, err := DecompressData(&CompressedAsset{
			Data:            decrypted,
			CompressionType: CompressionGzip,
		})
		if err != nil {
			t.Fatalf("Decompression failed: %v", err)
		}

		// Verify final result
		if !bytes.Equal(testData, finalData) {
			t.Error("Final data should match original")
		}

		t.Logf("Integration test successful:")
		t.Logf("  Original size: %d bytes", len(testData))
		t.Logf("  Compressed size: %d bytes (%.2f%% ratio)",
			compressed.CompressedSize, compressed.GetCompressionRatio())
		t.Logf("  Encrypted size: %d bytes (%.2f%% overhead)",
			encrypted.GetEncryptedSize(), encrypted.GetOverheadPercentage())
		t.Logf("  Integrity hash: %s", checksum.GetChecksumString())
	})
}

// BenchmarkAdvancedFeatures provides benchmarks for advanced features
func BenchmarkAdvancedFeatures(b *testing.B) {
	b.Run("Compression Benchmark", func(b *testing.B) {
		testData := make([]byte, 10000)
		rand.Read(testData)

		config := &CompressionConfig{
			Type:      CompressionGzip,
			Level:     6,
			Selective: false,
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := CompressData(testData, config)
			if err != nil {
				b.Fatalf("Compression failed: %v", err)
			}
		}
	})

	b.Run("Encryption Benchmark", func(b *testing.B) {
		testData := make([]byte, 10000)
		rand.Read(testData)

		config := DefaultEncryptionConfig()
		password := "benchmarkPassword"

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := EncryptData(testData, password, config)
			if err != nil {
				b.Fatalf("Encryption failed: %v", err)
			}
		}
	})

	b.Run("Integrity Check Benchmark", func(b *testing.B) {
		testData := make([]byte, 10000)
		rand.Read(testData)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := CalculateChecksum(testData, "SHA-256")
			if err != nil {
				b.Fatalf("Checksum calculation failed: %v", err)
			}
		}
	})
}
