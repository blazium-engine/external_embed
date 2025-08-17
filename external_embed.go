package external_embed

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Asset represents a single file asset with metadata
type Asset struct {
	Path     string    `json:"path"`               // Full path of the asset
	FileSize int64     `json:"size"`               // File size in bytes
	FileTime time.Time `json:"mod_time"`           // Last modification time
	DirFlag  bool      `json:"is_dir"`             // Whether this is a directory
	Data     []byte    `json:"-"`                  // File content, not serialized to JSON
	Children []string  `json:"children,omitempty"` // For directories
}

// Implement fs.FileInfo interface
func (a *Asset) Name() string { return filepath.Base(a.Path) }
func (a *Asset) Size() int64  { return a.FileSize }
func (a *Asset) Mode() fs.FileMode {
	if a.DirFlag {
		return fs.ModeDir | 0755
	}
	return 0644
}
func (a *Asset) ModTime() time.Time { return a.FileTime }
func (a *Asset) IsDir() bool        { return a.DirFlag }
func (a *Asset) Sys() interface{}   { return nil }

// ExternalEmbed represents an external binary file containing embedded assets
type ExternalEmbed struct {
	assets map[string]*Asset
	path   string
	flags  PackFlags
}

// PackFlags defines options for folder packing
type PackFlags struct {
	IncludeHidden bool // Include hidden files (starting with .)
	IncludeTemp   bool // Include temporary files (.tmp, .temp, ~backup)
	IncludeBackup bool // Include backup files (starting with ~)
}

// DefaultPackFlags returns the default packing flags
func DefaultPackFlags() PackFlags {
	return PackFlags{
		IncludeHidden: false,
		IncludeTemp:   false,
		IncludeBackup: false,
	}
}

// dirEntry implements fs.DirEntry for embedded assets
type dirEntry struct {
	asset *Asset
}

func (de *dirEntry) Name() string               { return de.asset.Name() }
func (de *dirEntry) IsDir() bool                { return de.asset.IsDir() }
func (de *dirEntry) Type() fs.FileMode          { return de.asset.Mode() }
func (de *dirEntry) Info() (fs.FileInfo, error) { return de.asset, nil }

// file implements fs.File for embedded assets
type file struct {
	asset  *Asset
	reader *bytes.Reader
}

func (f *file) Read(p []byte) (n int, err error)              { return f.reader.Read(p) }
func (f *file) Close() error                                  { return nil }
func (f *file) Stat() (fs.FileInfo, error)                    { return f.asset, nil }
func (f *file) Seek(offset int64, whence int) (int64, error)  { return f.reader.Seek(offset, whence) }
func (f *file) ReadAt(p []byte, off int64) (n int, err error) { return f.reader.ReadAt(p, off) }

// dirFile implements fs.File for directories
type dirFile struct {
	asset *Asset
	ee    *ExternalEmbed
	pos   int
}

func (df *dirFile) Read(p []byte) (n int, err error) { return 0, io.EOF }
func (df *dirFile) Close() error                     { return nil }
func (df *dirFile) Stat() (fs.FileInfo, error)       { return df.asset, nil }
func (df *dirFile) ReadDir(n int) ([]fs.DirEntry, error) {
	if n <= 0 {
		n = len(df.asset.Children)
	}

	var entries []fs.DirEntry
	for i := df.pos; i < len(df.asset.Children) && len(entries) < n; i++ {
		childAsset := df.ee.assets[df.asset.Children[i]]
		if childAsset != nil {
			entries = append(entries, &dirEntry{asset: childAsset})
		}
		df.pos = i + 1
	}

	return entries, nil
}

// embedFS implements fs.FS for embedded assets
type embedFS struct {
	ee *ExternalEmbed
}

func (efs *embedFS) Open(name string) (fs.File, error) { return efs.ee.Open(name) }

// New creates a new ExternalEmbed instance
func New(folderPath string) (*ExternalEmbed, error) {
	return NewWithFlags(folderPath, DefaultPackFlags())
}

// NewWithFlags creates a new ExternalEmbed instance with configurable packing flags
func NewWithFlags(folderPath string, flags PackFlags) (*ExternalEmbed, error) {
	ee := &ExternalEmbed{
		assets: make(map[string]*Asset),
		path:   folderPath,
		flags:  flags,
	}

	if err := ee.collectAssets(folderPath); err != nil {
		return nil, fmt.Errorf("failed to collect assets: %w", err)
	}

	return ee, nil
}

// collectAssets recursively collects all files and directories from the specified folder
func (ee *ExternalEmbed) collectAssets(folderPath string) error {
	// Create a virtual root directory
	rootAsset := &Asset{
		Path:     ".",
		FileSize: 0,
		FileTime: time.Now(),
		DirFlag:  true,
		Children: []string{},
	}
	ee.assets["."] = rootAsset

	return filepath.Walk(folderPath, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Calculate relative path from the base folder
		relPath, err := filepath.Rel(folderPath, path)
		if err != nil {
			return err
		}

		// Skip the root folder itself
		if relPath == "." {
			return nil
		}

		// Normalize path separators for consistency
		relPath = filepath.ToSlash(relPath)

		// Apply packing flags
		if !ee.flags.IncludeHidden && isHidden(relPath) {
			return nil
		}
		if !ee.flags.IncludeTemp && isTemp(relPath) {
			return nil
		}
		if !ee.flags.IncludeBackup && isBackup(relPath) {
			return nil
		}

		asset := &Asset{
			Path:     relPath,
			FileSize: info.Size(),
			FileTime: info.ModTime(),
			DirFlag:  info.IsDir(),
		}

		if !info.IsDir() {
			// Read file content
			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("failed to read file %s: %w", path, err)
			}
			asset.Data = data
		} else {
			// For directories, collect child names
			entries, err := os.ReadDir(path)
			if err != nil {
				return fmt.Errorf("failed to read directory %s: %w", path, err)
			}

			for _, entry := range entries {
				childPath := filepath.Join(relPath, entry.Name())
				childPath = filepath.ToSlash(childPath)
				asset.Children = append(asset.Children, childPath)
			}
			sort.Strings(asset.Children)
		}

		ee.assets[relPath] = asset

		// Add this asset to the root directory's children
		rootAsset.Children = append(rootAsset.Children, relPath)

		return nil
	})
}

// ReadFile reads a single file and returns its content
func (ee *ExternalEmbed) ReadFile(filename string) ([]byte, error) {
	asset, exists := ee.assets[filename]
	if !exists {
		return nil, &fs.PathError{Op: "read", Path: filename, Err: fs.ErrNotExist}
	}

	if asset.DirFlag {
		return nil, &fs.PathError{Op: "read", Path: filename, Err: fs.ErrInvalid}
	}

	return asset.Data, nil
}

// ReadDir reads the contents of a directory
func (ee *ExternalEmbed) ReadDir(dirname string) ([]fs.DirEntry, error) {
	asset, exists := ee.assets[dirname]
	if !exists {
		return nil, &fs.PathError{Op: "readdir", Path: dirname, Err: fs.ErrNotExist}
	}

	if !asset.DirFlag {
		return nil, &fs.PathError{Op: "readdir", Path: dirname, Err: fs.ErrInvalid}
	}

	var entries []fs.DirEntry
	for _, childName := range asset.Children {
		childAsset := ee.assets[childName]
		if childAsset != nil {
			entries = append(entries, &dirEntry{asset: childAsset})
		}
	}

	return entries, nil
}

// Open opens a file for reading
func (ee *ExternalEmbed) Open(name string) (fs.File, error) {
	asset, exists := ee.assets[name]
	if !exists {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}

	if asset.DirFlag {
		return &dirFile{asset: asset, ee: ee}, nil
	}

	return &file{asset: asset, reader: bytes.NewReader(asset.Data)}, nil
}

// EmbedFS returns a filesystem interface
func (ee *ExternalEmbed) EmbedFS() fs.FS {
	return &embedFS{ee: ee}
}

// AssetCount returns the number of assets in the package
func (ee *ExternalEmbed) AssetCount() int {
	return len(ee.assets)
}

// BuildBinary creates a binary file containing all assets
func (ee *ExternalEmbed) BuildBinary(outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	// Write magic number and version
	magic := []byte("EXTEMBED")
	if _, err := file.Write(magic); err != nil {
		return fmt.Errorf("failed to write magic number: %w", err)
	}

	version := uint32(1)
	if err := binary.Write(file, binary.LittleEndian, version); err != nil {
		return fmt.Errorf("failed to write version: %w", err)
	}

	// Write asset count
	assetCount := uint32(len(ee.assets))
	if err := binary.Write(file, binary.LittleEndian, assetCount); err != nil {
		return fmt.Errorf("failed to write asset count: %w", err)
	}

	// Write asset metadata and data
	for _, asset := range ee.assets {
		// Write asset metadata as JSON
		metadata, err := json.Marshal(asset)
		if err != nil {
			return fmt.Errorf("failed to marshal asset metadata: %w", err)
		}

		metadataSize := uint32(len(metadata))
		if err := binary.Write(file, binary.LittleEndian, metadataSize); err != nil {
			return fmt.Errorf("failed to write metadata size: %w", err)
		}

		if _, err := file.Write(metadata); err != nil {
			return fmt.Errorf("failed to write metadata: %w", err)
		}

		// Write file data if not a directory
		if !asset.DirFlag {
			dataSize := uint64(len(asset.Data))
			if err := binary.Write(file, binary.LittleEndian, dataSize); err != nil {
				return fmt.Errorf("failed to write data size: %w", err)
			}

			if _, err := file.Write(asset.Data); err != nil {
				return fmt.Errorf("failed to write file data: %w", err)
			}
		}
	}

	return nil
}

// LoadFromBinary loads assets from a binary file
func LoadFromBinary(binaryPath string) (*ExternalEmbed, error) {
	file, err := os.Open(binaryPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open binary file: %w", err)
	}
	defer file.Close()

	// Read and verify magic number
	magic := make([]byte, 8)
	if _, err := io.ReadFull(file, magic); err != nil {
		return nil, fmt.Errorf("failed to read magic number: %w", err)
	}

	if string(magic) != "EXTEMBED" {
		return nil, fmt.Errorf("invalid binary format: expected EXTEMBED, got %s", string(magic))
	}

	// Read version
	var version uint32
	if err := binary.Read(file, binary.LittleEndian, &version); err != nil {
		return nil, fmt.Errorf("failed to read version: %w", err)
	}

	if version != 1 {
		return nil, fmt.Errorf("unsupported version: %d", version)
	}

	// Read asset count
	var assetCount uint32
	if err := binary.Read(file, binary.LittleEndian, &assetCount); err != nil {
		return nil, fmt.Errorf("failed to read asset count: %w", err)
	}

	ee := &ExternalEmbed{
		assets: make(map[string]*Asset),
		path:   binaryPath,
	}

	// Read all assets
	for i := uint32(0); i < assetCount; i++ {
		// Read metadata size
		var metadataSize uint32
		if err := binary.Read(file, binary.LittleEndian, &metadataSize); err != nil {
			return nil, fmt.Errorf("failed to read metadata size for asset %d: %w", i, err)
		}

		// Read metadata
		metadata := make([]byte, metadataSize)
		if _, err := io.ReadFull(file, metadata); err != nil {
			return nil, fmt.Errorf("failed to read metadata for asset %d: %w", i, err)
		}

		// Unmarshal asset
		var asset Asset
		if err := json.Unmarshal(metadata, &asset); err != nil {
			return nil, fmt.Errorf("failed to unmarshal asset %d: %w", i, err)
		}

		// Read file data if not a directory
		if !asset.DirFlag {
			var dataSize uint64
			if err := binary.Read(file, binary.LittleEndian, &dataSize); err != nil {
				return nil, fmt.Errorf("failed to read data size for asset %d: %w", i, err)
			}

			asset.Data = make([]byte, dataSize)
			if _, err := io.ReadFull(file, asset.Data); err != nil {
				return nil, fmt.Errorf("failed to read file data for asset %d: %w", i, err)
			}
		}

		ee.assets[asset.Path] = &asset
	}

	return ee, nil
}

// isHidden checks if a path is hidden (starts with .)
func isHidden(path string) bool {
	return len(path) > 0 && path[0] == '.'
}

// isTemp checks if a path is a temporary file (ends with .tmp, .temp)
func isTemp(path string) bool {
	ext := filepath.Ext(path)
	return ext == ".tmp" || ext == ".temp"
}

// isBackup checks if a path is a backup file (starts with ~)
func isBackup(path string) bool {
	return len(path) > 0 && path[0] == '~'
}
