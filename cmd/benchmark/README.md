# Benchmark Tool

The benchmark tool provides comprehensive performance testing for the `external_embed` package, measuring various operations including asset collection, serialization, file operations, and directory traversal.

## Features

- **Asset Collection Benchmarks**: Measure performance of collecting assets from directories with different flag combinations
- **Serialization Benchmarks**: Test binary building, loading, and round-trip operations
- **Read Operation Benchmarks**: Measure file reading, directory listing, and file opening performance
- **Directory Traversal Benchmarks**: Test filesystem interface and recursive directory operations
- **Memory Profiling**: Track memory allocation and garbage collection
- **CPU Profiling**: Generate CPU profiles for performance analysis
- **Cross-Platform Support**: Works on Windows, Linux, and macOS

## Usage

### Basic Usage

```bash
# Run all benchmarks
./benchmark -input <input_dir> -output <output_dir>

# Run specific benchmark types
./benchmark -input <input_dir> -output <output_dir> -type collection
./benchmark -input <input_dir> -output <output_dir> -type serialization
./benchmark -input <input_dir> -output <output_dir> -type read
./benchmark -input <input_dir> -output <output_dir> -type traversal
```

### Command Line Flags

| Flag | Description | Default | Required |
|------|-------------|---------|----------|
| `-input` | Input directory for benchmarks | | Yes |
| `-output` | Output directory for benchmark results | | Yes |
| `-type` | Benchmark type: all, collection, serialization, read, traversal | all | No |
| `-iterations` | Number of iterations for each benchmark | 10 | No |
| `-cpu-profile` | Enable CPU profiling | false | No |
| `-memory-profile` | Enable memory profiling | false | No |
| `-compression` | Test with compression (future feature) | false | No |
| `-encryption` | Test with encryption (future feature) | false | No |
| `-verbose` | Verbose output | false | No |

### Examples

```bash
# Run all benchmarks with verbose output
./benchmark -input ./assets -output ./results -verbose

# Run only collection benchmarks
./benchmark -input ./test_data -output ./bench_results -type collection

# Run with CPU and memory profiling
./benchmark -input ./assets -output ./results -cpu-profile -memory-profile

# Run with custom iterations
./benchmark -input ./assets -output ./results -iterations 100
```

## Benchmark Types

### 1. Asset Collection Benchmarks

Measures the performance of collecting assets from directories:

- **Default Collection**: Standard asset collection without special flags
- **Hidden Files**: Collection including hidden files (starting with .)
- **Hidden + Temp**: Collection including hidden and temporary files
- **All Files**: Collection including all file types

### 2. Serialization Benchmarks

Tests binary file operations:

- **Binary Building**: Time to create binary package from assets
- **Binary Loading**: Time to load assets from binary package
- **Round Trip**: Complete build + load cycle

### 3. Read Operation Benchmarks

Measures file access performance:

- **Read File**: Reading multiple files from package
- **Read Directory**: Listing directory contents multiple times
- **Open File**: Opening and closing files

### 4. Directory Traversal Benchmarks

Tests filesystem interface performance:

- **Filesystem Interface**: Using the `fs.FS` interface
- **Recursive Listing**: Traversing entire directory structure

## Output

The benchmark tool provides detailed output including:

- **Duration**: Time taken for each operation
- **Memory Allocated**: Memory allocated during the operation
- **Total Memory**: Total memory used by the process
- **GC Count**: Number of garbage collection cycles
- **File Size**: Size of generated binary files (when applicable)

### Example Output

```
=== Asset Collection Benchmarks ===
Benchmark: Asset Collection
  Duration: 1.1769ms
  Memory Allocated: 75.7 KB
  Total Memory: 369.7 KB
  GC Count: 0

Benchmark: Collection (Default)
  Duration: 544.4µs
  Memory Allocated: 8.0 KB
  Total Memory: 378.0 KB
  GC Count: 0
```

## Profiling

### CPU Profiling

Enable CPU profiling with `-cpu-profile` flag. This generates a `benchmark_cpu.prof` file that can be analyzed with:

```bash
go tool pprof benchmark_cpu.prof
```

### Memory Profiling

Enable memory profiling with `-memory-profile` flag. This generates a `benchmark_memory.prof` file that can be analyzed with:

```bash
go tool pprof benchmark_memory.prof
```

## Performance Considerations

- **Input Size**: Larger directories will take longer to process
- **File Types**: Binary files vs text files may show different performance characteristics
- **System Resources**: Available memory and CPU cores affect performance
- **Operating System**: Different OS platforms may show varying performance

## Future Enhancements

- **Compression Testing**: Benchmark different compression algorithms
- **Encryption Testing**: Measure encryption/decryption performance overhead
- **Parallel Processing**: Test performance with concurrent operations
- **Network Testing**: Measure performance over network storage
- **Comparison Mode**: Compare performance between different versions

## Building

```bash
# Build for current platform
go build -o benchmark ./cmd/benchmark/

# Build for specific platform
GOOS=linux GOARCH=amd64 go build -o benchmark-linux ./cmd/benchmark/
GOOS=windows GOARCH=amd64 go build -o benchmark.exe ./cmd/benchmark/
GOOS=darwin GOARCH=amd64 go build -o benchmark-mac ./cmd/benchmark/
```

## Dependencies

- Go 1.24 or later
- `external_embed` package (local dependency)
- Standard library packages: `flag`, `fmt`, `log`, `os`, `path/filepath`, `runtime`, `time`
