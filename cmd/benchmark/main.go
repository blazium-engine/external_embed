package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"time"

	"external_embed"
)

// BenchmarkConfig holds configuration for benchmarks
type BenchmarkConfig struct {
	InputDir      string
	OutputDir     string
	Iterations    int
	ProfileCPU    bool
	ProfileMemory bool
	Compression   bool
	Encryption    bool
	Verbose       bool
	BenchmarkType string
}

// BenchmarkResult holds the results of a benchmark
type BenchmarkResult struct {
	Name             string
	Duration         time.Duration
	MemoryAlloc      uint64
	MemoryTotal      uint64
	GCs              uint32
	FileSize         int64
	CompressedSize   int64
	CompressionRatio float64
	Error            error
}

func main() {
	config := parseFlags()

	if config.ProfileCPU {
		cpuFile, err := os.Create("benchmark_cpu.prof")
		if err != nil {
			log.Fatalf("Failed to create CPU profile: %v", err)
		}
		defer cpuFile.Close()
		pprof.StartCPUProfile(cpuFile)
		defer pprof.StopCPUProfile()
	}

	if config.ProfileMemory {
		defer func() {
			memFile, err := os.Create("benchmark_memory.prof")
			if err != nil {
				log.Fatalf("Failed to create memory profile: %v", err)
			}
			defer memFile.Close()
			pprof.WriteHeapProfile(memFile)
		}()
	}

	fmt.Printf("=== External Embed Benchmark Tool ===\n")
	fmt.Printf("Go Version: %s\n", runtime.Version())
	fmt.Printf("OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("CPU Cores: %d\n", runtime.NumCPU())
	fmt.Printf("Input Directory: %s\n", config.InputDir)
	fmt.Printf("Output Directory: %s\n", config.OutputDir)
	fmt.Printf("Iterations: %d\n", config.Iterations)
	fmt.Printf("Compression: %t\n", config.Compression)
	fmt.Printf("Encryption: %t\n", config.Encryption)
	fmt.Println()

	// Run benchmarks based on type
	switch config.BenchmarkType {
	case "all":
		runAllBenchmarks(config)
	case "collection":
		runCollectionBenchmarks(config)
	case "serialization":
		runSerializationBenchmarks(config)
	case "read":
		runReadBenchmarks(config)
	case "traversal":
		runTraversalBenchmarks(config)
	default:
		log.Fatalf("Unknown benchmark type: %s", config.BenchmarkType)
	}
}

func parseFlags() *BenchmarkConfig {
	config := &BenchmarkConfig{}

	flag.StringVar(&config.InputDir, "input", "", "Input directory for benchmarks (required)")
	flag.StringVar(&config.OutputDir, "output", "", "Output directory for benchmark results (required)")
	flag.IntVar(&config.Iterations, "iterations", 10, "Number of iterations for each benchmark")
	flag.BoolVar(&config.ProfileCPU, "cpu-profile", false, "Enable CPU profiling")
	flag.BoolVar(&config.ProfileMemory, "memory-profile", false, "Enable memory profiling")
	flag.BoolVar(&config.Compression, "compression", false, "Test with compression")
	flag.BoolVar(&config.Encryption, "encryption", false, "Test with encryption")
	flag.BoolVar(&config.Verbose, "verbose", false, "Verbose output")
	flag.StringVar(&config.BenchmarkType, "type", "all", "Benchmark type: all, collection, serialization, read, traversal")

	flag.Parse()

	if config.InputDir == "" || config.OutputDir == "" {
		fmt.Fprintf(os.Stderr, "Error: Both -input and -output are required\n\n")
		flag.Usage()
		os.Exit(1)
	}

	return config
}

func runAllBenchmarks(config *BenchmarkConfig) {
	fmt.Println("Running all benchmarks...")

	// Asset collection benchmarks
	runCollectionBenchmarks(config)

	// Serialization benchmarks
	runSerializationBenchmarks(config)

	// Read operation benchmarks
	runReadBenchmarks(config)

	// Directory traversal benchmarks
	runTraversalBenchmarks(config)
}

func runCollectionBenchmarks(config *BenchmarkConfig) {
	fmt.Println("\n=== Asset Collection Benchmarks ===")

	// Benchmark asset collection
	result := benchmarkAssetCollection(config)
	printBenchmarkResult(result)

	// Benchmark with different flags
	flags := []external_embed.PackFlags{
		{IncludeHidden: false, IncludeTemp: false, IncludeBackup: false},
		{IncludeHidden: true, IncludeTemp: false, IncludeBackup: false},
		{IncludeHidden: true, IncludeTemp: true, IncludeBackup: false},
		{IncludeHidden: true, IncludeTemp: true, IncludeBackup: true},
	}

	flagNames := []string{"Default", "Hidden", "Hidden+Temp", "All"}

	for i, flag := range flags {
		result := benchmarkAssetCollectionWithFlags(config, flag)
		result.Name = fmt.Sprintf("Collection (%s)", flagNames[i])
		printBenchmarkResult(result)
	}
}

func runSerializationBenchmarks(config *BenchmarkConfig) {
	fmt.Println("\n=== Serialization Benchmarks ===")

	// Create external embed first
	ee, err := external_embed.New(config.InputDir)
	if err != nil {
		log.Fatalf("Failed to create external embed: %v", err)
	}

	// Benchmark binary building
	result := benchmarkBinaryBuilding(config, ee)
	printBenchmarkResult(result)

	// Benchmark binary loading
	result = benchmarkBinaryLoading(config)
	printBenchmarkResult(result)

	// Benchmark round-trip (build + load)
	result = benchmarkRoundTrip(config, ee)
	printBenchmarkResult(result)
}

func runReadBenchmarks(config *BenchmarkConfig) {
	fmt.Println("\n=== Read Operation Benchmarks ===")

	// Load the package first
	ee, err := external_embed.LoadFromBinary(filepath.Join(config.OutputDir, "benchmark_package.bin"))
	if err != nil {
		log.Fatalf("Failed to load package for read benchmarks: %v", err)
	}

	// Benchmark ReadFile operations
	result := benchmarkReadFile(config, ee)
	printBenchmarkResult(result)

	// Benchmark ReadDir operations
	result = benchmarkReadDir(config, ee)
	printBenchmarkResult(result)

	// Benchmark Open operations
	result = benchmarkOpen(config, ee)
	printBenchmarkResult(result)
}

func runTraversalBenchmarks(config *BenchmarkConfig) {
	fmt.Println("\n=== Directory Traversal Benchmarks ===")

	// Load the package first
	ee, err := external_embed.LoadFromBinary(filepath.Join(config.OutputDir, "benchmark_package.bin"))
	if err != nil {
		log.Fatalf("Failed to load package for traversal benchmarks: %v", err)
	}

	// Benchmark filesystem interface
	result := benchmarkFilesystemInterface(config, ee)
	printBenchmarkResult(result)

	// Benchmark recursive directory listing
	result = benchmarkRecursiveListing(config, ee)
	printBenchmarkResult(result)
}

func benchmarkAssetCollection(config *BenchmarkConfig) BenchmarkResult {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	startAlloc := m.Alloc

	start := time.Now()

	_, err := external_embed.New(config.InputDir)

	duration := time.Since(start)

	runtime.ReadMemStats(&m)
	endAlloc := m.Alloc

	return BenchmarkResult{
		Name:        "Asset Collection",
		Duration:    duration,
		MemoryAlloc: endAlloc - startAlloc,
		MemoryTotal: m.TotalAlloc,
		GCs:         m.NumGC,
		Error:       err,
	}
}

func benchmarkAssetCollectionWithFlags(config *BenchmarkConfig, flags external_embed.PackFlags) BenchmarkResult {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	startAlloc := m.Alloc

	start := time.Now()

	_, err := external_embed.NewWithFlags(config.InputDir, flags)

	duration := time.Since(start)

	runtime.ReadMemStats(&m)
	endAlloc := m.Alloc

	return BenchmarkResult{
		Name:        "Asset Collection with Flags",
		Duration:    duration,
		MemoryAlloc: endAlloc - startAlloc,
		MemoryTotal: m.TotalAlloc,
		GCs:         m.NumGC,
		Error:       err,
	}
}

func benchmarkBinaryBuilding(config *BenchmarkConfig, ee *external_embed.ExternalEmbed) BenchmarkResult {
	outputPath := filepath.Join(config.OutputDir, "benchmark_package.bin")

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	startAlloc := m.Alloc

	start := time.Now()

	err := ee.BuildBinary(outputPath)

	duration := time.Since(start)

	runtime.ReadMemStats(&m)
	endAlloc := m.Alloc

	// Get file size
	fileInfo, _ := os.Stat(outputPath)
	fileSize := int64(0)
	if fileInfo != nil {
		fileSize = fileInfo.Size()
	}

	return BenchmarkResult{
		Name:        "Binary Building",
		Duration:    duration,
		MemoryAlloc: endAlloc - startAlloc,
		MemoryTotal: m.TotalAlloc,
		GCs:         m.NumGC,
		FileSize:    fileSize,
		Error:       err,
	}
}

func benchmarkBinaryLoading(config *BenchmarkConfig) BenchmarkResult {
	inputPath := filepath.Join(config.OutputDir, "benchmark_package.bin")

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	startAlloc := m.Alloc

	start := time.Now()

	_, err := external_embed.LoadFromBinary(inputPath)

	duration := time.Since(start)

	runtime.ReadMemStats(&m)
	endAlloc := m.Alloc

	return BenchmarkResult{
		Name:        "Binary Loading",
		Duration:    duration,
		MemoryAlloc: endAlloc - startAlloc,
		MemoryTotal: m.TotalAlloc,
		GCs:         m.NumGC,
		Error:       err,
	}
}

func benchmarkRoundTrip(config *BenchmarkConfig, ee *external_embed.ExternalEmbed) BenchmarkResult {
	outputPath := filepath.Join(config.OutputDir, "benchmark_roundtrip.bin")

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	startAlloc := m.Alloc

	start := time.Now()

	// Build binary
	err := ee.BuildBinary(outputPath)
	if err != nil {
		return BenchmarkResult{
			Name:  "Round Trip",
			Error: err,
		}
	}

	// Load binary
	_, err = external_embed.LoadFromBinary(outputPath)

	duration := time.Since(start)

	runtime.ReadMemStats(&m)
	endAlloc := m.Alloc

	return BenchmarkResult{
		Name:        "Round Trip (Build + Load)",
		Duration:    duration,
		MemoryAlloc: endAlloc - startAlloc,
		MemoryTotal: m.TotalAlloc,
		GCs:         m.NumGC,
		Error:       err,
	}
}

func benchmarkReadFile(config *BenchmarkConfig, ee *external_embed.ExternalEmbed) BenchmarkResult {
	// Get a list of files to read
	entries, err := ee.ReadDir(".")
	if err != nil {
		return BenchmarkResult{
			Name:  "Read File",
			Error: err,
		}
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	startAlloc := m.Alloc

	start := time.Now()

	// Read first few files
	count := 0
	for _, entry := range entries {
		if count >= 10 { // Limit to 10 files
			break
		}
		if !entry.IsDir() {
			_, err := ee.ReadFile(entry.Name())
			if err != nil {
				continue
			}
			count++
		}
	}

	duration := time.Since(start)

	runtime.ReadMemStats(&m)
	endAlloc := m.Alloc

	return BenchmarkResult{
		Name:        "Read File (10 files)",
		Duration:    duration,
		MemoryAlloc: endAlloc - startAlloc,
		MemoryTotal: m.TotalAlloc,
		GCs:         m.NumGC,
		Error:       nil,
	}
}

func benchmarkReadDir(config *BenchmarkConfig, ee *external_embed.ExternalEmbed) BenchmarkResult {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	startAlloc := m.Alloc

	start := time.Now()

	// Read directories multiple times
	for i := 0; i < 100; i++ {
		_, err := ee.ReadDir(".")
		if err != nil {
			return BenchmarkResult{
				Name:  "Read Directory",
				Error: err,
			}
		}
	}

	duration := time.Since(start)

	runtime.ReadMemStats(&m)
	endAlloc := m.Alloc

	return BenchmarkResult{
		Name:        "Read Directory (100x)",
		Duration:    duration,
		MemoryAlloc: endAlloc - startAlloc,
		MemoryTotal: m.TotalAlloc,
		GCs:         m.NumGC,
		Error:       nil,
	}
}

func benchmarkOpen(config *BenchmarkConfig, ee *external_embed.ExternalEmbed) BenchmarkResult {
	// Get a list of files to open
	entries, err := ee.ReadDir(".")
	if err != nil {
		return BenchmarkResult{
			Name:  "Open File",
			Error: err,
		}
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	startAlloc := m.Alloc

	start := time.Now()

	// Open first few files
	count := 0
	for _, entry := range entries {
		if count >= 10 { // Limit to 10 files
			break
		}
		if !entry.IsDir() {
			file, err := ee.Open(entry.Name())
			if err != nil {
				continue
			}
			file.Close()
			count++
		}
	}

	duration := time.Since(start)

	runtime.ReadMemStats(&m)
	endAlloc := m.Alloc

	return BenchmarkResult{
		Name:        "Open File (10 files)",
		Duration:    duration,
		MemoryAlloc: endAlloc - startAlloc,
		MemoryTotal: m.TotalAlloc,
		GCs:         m.NumGC,
		Error:       nil,
	}
}

func benchmarkFilesystemInterface(config *BenchmarkConfig, ee *external_embed.ExternalEmbed) BenchmarkResult {
	fsys := ee.EmbedFS()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	startAlloc := m.Alloc

	start := time.Now()

	// Use filesystem interface
	file, err := fsys.Open(".")
	if err != nil {
		return BenchmarkResult{
			Name:  "Filesystem Interface",
			Error: err,
		}
	}
	defer file.Close()

	// Read directory entries
	dirFile, ok := file.(interface {
		ReadDir(n int) ([]os.FileInfo, error)
	})
	if ok {
		_, err = dirFile.ReadDir(0)
	}

	duration := time.Since(start)

	runtime.ReadMemStats(&m)
	endAlloc := m.Alloc

	return BenchmarkResult{
		Name:        "Filesystem Interface",
		Duration:    duration,
		MemoryAlloc: endAlloc - startAlloc,
		MemoryTotal: m.TotalAlloc,
		GCs:         m.NumGC,
		Error:       err,
	}
}

func benchmarkRecursiveListing(config *BenchmarkConfig, ee *external_embed.ExternalEmbed) BenchmarkResult {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	startAlloc := m.Alloc

	start := time.Now()

	// Recursively list all directories
	var listDir func(string) error
	listDir = func(dir string) error {
		entries, err := ee.ReadDir(dir)
		if err != nil {
			return err
		}

		for _, entry := range entries {
			if entry.IsDir() {
				newPath := filepath.Join(dir, entry.Name())
				if newPath == "." {
					newPath = entry.Name()
				}
				listDir(newPath)
			}
		}
		return nil
	}

	err := listDir(".")

	duration := time.Since(start)

	runtime.ReadMemStats(&m)
	endAlloc := m.Alloc

	return BenchmarkResult{
		Name:        "Recursive Directory Listing",
		Duration:    duration,
		MemoryAlloc: endAlloc - startAlloc,
		MemoryTotal: m.TotalAlloc,
		GCs:         m.NumGC,
		Error:       err,
	}
}

func printBenchmarkResult(result BenchmarkResult) {
	fmt.Printf("Benchmark: %s\n", result.Name)

	if result.Error != nil {
		fmt.Printf("  Error: %v\n", result.Error)
		return
	}

	fmt.Printf("  Duration: %v\n", result.Duration)
	fmt.Printf("  Memory Allocated: %s\n", formatBytes(result.MemoryAlloc))
	fmt.Printf("  Total Memory: %s\n", formatBytes(result.MemoryTotal))
	fmt.Printf("  GC Count: %d\n", result.GCs)

	if result.FileSize > 0 {
		fmt.Printf("  File Size: %s\n", formatBytes(uint64(result.FileSize)))
	}

	if result.CompressedSize > 0 {
		fmt.Printf("  Compressed Size: %s\n", formatBytes(uint64(result.CompressedSize)))
		fmt.Printf("  Compression Ratio: %.2f%%\n", result.CompressionRatio)
	}

	fmt.Println()
}

func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
