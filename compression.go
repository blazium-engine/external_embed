package external_embed

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/pierrec/lz4/v4"
)

// CompressionType represents the type of compression to use
type CompressionType int

const (
	CompressionNone CompressionType = iota
	CompressionGzip
	CompressionZstd
	CompressionLz4
)

// CompressionConfig holds configuration for compression
type CompressionConfig struct {
	Type      CompressionType
	Level     int
	MinSize   int64 // Only compress files larger than this size
	MaxSize   int64 // Don't compress files larger than this size
	Selective bool  // Enable selective compression
	Benchmark bool  // Enable compression benchmarking
}

// DefaultCompressionConfig returns the default compression configuration
func DefaultCompressionConfig() *CompressionConfig {
	return &CompressionConfig{
		Type:      CompressionGzip,
		Level:     6,                 // Default gzip level
		MinSize:   1024,              // 1KB minimum
		MaxSize:   100 * 1024 * 1024, // 100MB maximum
		Selective: true,
		Benchmark: false,
	}
}

// CompressedAsset represents a compressed asset with metadata
type CompressedAsset struct {
	OriginalSize     int64
	CompressedSize   int64
	CompressionType  CompressionType
	CompressionLevel int
	Data             []byte
	Checksum         []byte
}

// CompressionResult holds the result of compression operations
type CompressionResult struct {
	OriginalSize     int64
	CompressedSize   int64
	CompressionRatio float64
	TimeTaken        int64 // nanoseconds
	Error            error
}

// CompressData compresses data using the specified compression type and level
func CompressData(data []byte, config *CompressionConfig) (*CompressedAsset, error) {
	if config == nil {
		config = DefaultCompressionConfig()
	}

	// Check if we should compress this data
	if config.Selective {
		if int64(len(data)) < config.MinSize || int64(len(data)) > config.MaxSize {
			return &CompressedAsset{
				OriginalSize:    int64(len(data)),
				CompressedSize:  int64(len(data)),
				CompressionType: CompressionNone,
				Data:            data,
			}, nil
		}
	}

	var compressedData []byte
	var err error

	switch config.Type {
	case CompressionGzip:
		compressedData, err = compressGzip(data, config.Level)
	case CompressionZstd:
		compressedData, err = compressZstd(data, config.Level)
	case CompressionLz4:
		compressedData, err = compressLz4(data, config.Level)
	case CompressionNone:
		return &CompressedAsset{
			OriginalSize:    int64(len(data)),
			CompressedSize:  int64(len(data)),
			CompressionType: CompressionNone,
			Data:            data,
		}, nil
	default:
		return nil, fmt.Errorf("unsupported compression type: %d", config.Type)
	}

	if err != nil {
		return nil, fmt.Errorf("compression failed: %w", err)
	}

	// Calculate compression ratio
	originalSize := int64(len(data))
	compressedSize := int64(len(compressedData))
	ratio := float64(compressedSize) / float64(originalSize) * 100

	// If compression didn't help, return uncompressed
	if ratio >= 100 {
		return &CompressedAsset{
			OriginalSize:    originalSize,
			CompressedSize:  originalSize,
			CompressionType: CompressionNone,
			Data:            data,
		}, nil
	}

	return &CompressedAsset{
		OriginalSize:     originalSize,
		CompressedSize:   compressedSize,
		CompressionType:  config.Type,
		CompressionLevel: config.Level,
		Data:             compressedData,
	}, nil
}

// DecompressData decompresses data using the specified compression type
func DecompressData(compressedAsset *CompressedAsset) ([]byte, error) {
	if compressedAsset.CompressionType == CompressionNone {
		return compressedAsset.Data, nil
	}

	var decompressedData []byte
	var err error

	switch compressedAsset.CompressionType {
	case CompressionGzip:
		decompressedData, err = decompressGzip(compressedAsset.Data)
	case CompressionZstd:
		decompressedData, err = decompressZstd(compressedAsset.Data)
	case CompressionLz4:
		decompressedData, err = decompressLz4(compressedAsset.Data)
	default:
		return nil, fmt.Errorf("unsupported compression type: %d", compressedAsset.CompressionType)
	}

	if err != nil {
		return nil, fmt.Errorf("decompression failed: %w", err)
	}

	return decompressedData, nil
}

// compressGzip compresses data using gzip
func compressGzip(data []byte, level int) ([]byte, error) {
	var buf bytes.Buffer

	// Validate compression level
	if level < gzip.NoCompression || level > gzip.BestCompression {
		level = gzip.DefaultCompression
	}

	writer, err := gzip.NewWriterLevel(&buf, level)
	if err != nil {
		return nil, err
	}

	if _, err := writer.Write(data); err != nil {
		writer.Close()
		return nil, err
	}

	if err := writer.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// decompressGzip decompresses gzip data
func decompressGzip(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	return io.ReadAll(reader)
}

// compressZstd compresses data using zstd
func compressZstd(data []byte, level int) ([]byte, error) {
	// Validate compression level
	if level < 1 || level > 22 {
		level = 3 // Default zstd level
	}

	encoder, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.EncoderLevel(level)))
	if err != nil {
		return nil, err
	}
	defer encoder.Close()

	return encoder.EncodeAll(data, nil), nil
}

// decompressZstd decompresses zstd data
func decompressZstd(data []byte) ([]byte, error) {
	decoder, err := zstd.NewReader(nil)
	if err != nil {
		return nil, err
	}
	defer decoder.Close()

	return decoder.DecodeAll(data, nil)
}

// compressLz4 compresses data using LZ4
func compressLz4(data []byte, level int) ([]byte, error) {
	// Validate compression level
	if level < 0 || level > 16 {
		level = 1 // Default LZ4 level
	}

	var buf bytes.Buffer
	writer := lz4.NewWriter(&buf)

	// Set compression level
	writer.Apply(lz4.CompressionLevelOption(lz4.CompressionLevel(level)))

	if _, err := writer.Write(data); err != nil {
		writer.Close()
		return nil, err
	}

	if err := writer.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// decompressLz4 decompresses LZ4 data
func decompressLz4(data []byte) ([]byte, error) {
	reader := lz4.NewReader(bytes.NewReader(data))
	return io.ReadAll(reader)
}

// BenchmarkCompression benchmarks different compression algorithms on the given data
func BenchmarkCompression(data []byte) map[CompressionType]*CompressionResult {
	results := make(map[CompressionType]*CompressionResult)

	// Test each compression type with different levels
	compressionTypes := []CompressionType{CompressionGzip, CompressionZstd, CompressionLz4}

	for _, compType := range compressionTypes {
		bestResult := &CompressionResult{OriginalSize: int64(len(data))}

		// Test different levels for each compression type
		var levels []int
		switch compType {
		case CompressionGzip:
			levels = []int{1, 6, 9}
		case CompressionZstd:
			levels = []int{1, 3, 6, 9, 12, 15, 18, 21}
		case CompressionLz4:
			levels = []int{1, 4, 8, 12, 16}
		}

		for _, level := range levels {
			config := &CompressionConfig{
				Type:  compType,
				Level: level,
			}

			start := time.Now().UnixNano()
			compressedAsset, err := CompressData(data, config)
			end := time.Now().UnixNano()

			if err != nil {
				continue
			}

			result := &CompressionResult{
				OriginalSize:     int64(len(data)),
				CompressedSize:   compressedAsset.CompressedSize,
				CompressionRatio: float64(compressedAsset.CompressedSize) / float64(len(data)) * 100,
				TimeTaken:        end - start,
				Error:            nil,
			}

			// Keep the best result for this compression type
			if bestResult.Error != nil || result.CompressedSize < bestResult.CompressedSize {
				*bestResult = *result
			}
		}

		results[compType] = bestResult
	}

	return results
}

// GetCompressionTypeName returns the human-readable name for a compression type
func GetCompressionTypeName(compType CompressionType) string {
	switch compType {
	case CompressionNone:
		return "None"
	case CompressionGzip:
		return "Gzip"
	case CompressionZstd:
		return "Zstd"
	case CompressionLz4:
		return "LZ4"
	default:
		return "Unknown"
	}
}

// IsCompressed returns true if the asset is compressed
func (ca *CompressedAsset) IsCompressed() bool {
	return ca.CompressionType != CompressionNone
}

// GetCompressionRatio returns the compression ratio as a percentage
func (ca *CompressedAsset) GetCompressionRatio() float64 {
	if ca.OriginalSize == 0 {
		return 0
	}
	return float64(ca.CompressedSize) / float64(ca.OriginalSize) * 100
}

// GetSpaceSaved returns the amount of space saved in bytes
func (ca *CompressedAsset) GetSpaceSaved() int64 {
	return ca.OriginalSize - ca.CompressedSize
}
