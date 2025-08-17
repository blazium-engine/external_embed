# External Embed

A Go package that provides functionality similar to Go's `embed` package, but stores assets in external binary files instead of within the Go binary itself.

## Features

- **External Storage**: Assets are stored in separate binary files, reducing the size of your Go executable
- **Full Filesystem Interface**: Implements Go's `fs.FS` interface for seamless integration
- **Directory Support**: Handles nested directories and file hierarchies
- **Metadata Preservation**: Maintains file size, modification time, and other metadata
- **Efficient Binary Format**: Custom binary format with minimal overhead
- **Cross-Platform**: Works on all platforms supported by Go

## Installation

```bash
go get github.com/yourusername/external_embed
```

## Quick Start

### Creating an External Embed

```go
package main

import (
    "log"
    "external_embed"
)

func main() {
    // Create external embed from a folder
    ee, err := external_embed.New("./assets")
    if err != nil {
        log.Fatal(err)
    }
    
    // Build binary file
    err = ee.BuildBinary("assets.bin")
    if err != nil {
        log.Fatal(err)
    }
}
```

### Loading and Using Assets

```go
package main

import (
    "fmt"
    "log"
    "external_embed"
)

func main() {
    // Load assets from binary file
    ee, err := external_embed.LoadFromBinary("assets.bin")
    if err != nil {
        log.Fatal(err)
    }
    
    // Read a file
    data, err := ee.ReadFile("config.json")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(string(data))
    
    // List directory contents
    entries, err := ee.ReadDir("images")
    if err != nil {
        log.Fatal(err)
    }
    
    for _, entry := range entries {
        fmt.Printf("- %s\n", entry.Name())
    }
    
    // Use as filesystem
    fsys := ee.EmbedFS()
    // ... use with any Go code that expects fs.FS
}
```

## API Reference

### Types

#### `ExternalEmbed`
Main struct that manages embedded assets.

#### `Asset`
Represents a single file or directory asset with metadata.

### Functions

#### `New(folderPath string) (*ExternalEmbed, error)`
Creates a new `ExternalEmbed` instance by collecting all files and directories from the specified folder.

#### `LoadFromBinary(binaryPath string) (*ExternalEmbed, error)`
Loads assets from a binary file created by `BuildBinary`.

### Methods

#### `ReadFile(filename string) ([]byte, error)`
Reads a single file and returns its content.

#### `ReadDir(dirname string) ([]fs.DirEntry, error)`
Reads the contents of a directory.

#### `Open(name string) (fs.File, error)`
Opens a file for reading, implementing the `fs.FS` interface.

#### `EmbedFS() fs.FS`
Returns a filesystem interface that can be used with any Go code expecting `fs.FS`.

#### `BuildBinary(outputPath string) error`
Creates a binary file containing all assets.

## Binary Format

The external binary format uses the following structure:

1. **Magic Number**: 8 bytes ("EXTEMBED")
2. **Version**: 4 bytes (little-endian uint32)
3. **Asset Count**: 4 bytes (little-endian uint32)
4. **Assets**: For each asset:
   - Metadata size: 4 bytes (little-endian uint32)
   - Metadata: JSON-encoded asset information
   - Data size: 8 bytes (little-endian uint64, only for files)
   - Data: Raw file content (only for files)

## Use Cases

- **Web Applications**: Store static assets (HTML, CSS, JS, images) externally
- **Desktop Applications**: Keep large resource files separate from the executable
- **CLI Tools**: Embed configuration files and templates
- **Games**: Store game assets, levels, and resources
- **Microservices**: Share common assets across multiple services

## Performance Considerations

- **Memory Usage**: All assets are loaded into memory when loading from binary
- **File Access**: File access is O(1) for lookups using the internal map
- **Binary Size**: Binary files are typically 5-15% larger than the original assets due to metadata overhead

## Examples

See the `example/` directory for complete working examples.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the LICENSE file for details.
