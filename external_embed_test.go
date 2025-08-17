package external_embed

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	// Create a temporary test directory
	testDir, err := os.MkdirTemp("", "external_embed_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(testDir)

	// Create test files
	testFile := filepath.Join(testDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("Hello, World!"), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Create subdirectory
	subDir := filepath.Join(testDir, "subdir")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("Failed to create subdirectory: %v", err)
	}

	subFile := filepath.Join(subDir, "config.json")
	if err := os.WriteFile(subFile, []byte(`{"test": true}`), 0644); err != nil {
		t.Fatalf("Failed to write subfile: %v", err)
	}

	// Test creating external embed
	ee, err := New(testDir)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	// Verify assets were collected
	if len(ee.assets) < 3 { // root + test.txt + subdir + config.json
		t.Errorf("Expected at least 3 assets, got %d", len(ee.assets))
	}

	// Test reading file
	data, err := ee.ReadFile("test.txt")
	if err != nil {
		t.Errorf("ReadFile() failed: %v", err)
	}
	if string(data) != "Hello, World!" {
		t.Errorf("Expected 'Hello, World!', got '%s'", string(data))
	}

	// Test reading directory
	entries, err := ee.ReadDir("subdir")
	if err != nil {
		t.Errorf("ReadDir() failed: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("Expected 1 entry in subdir, got %d", len(entries))
	}

	// Test reading root directory
	rootEntries, err := ee.ReadDir(".")
	if err != nil {
		t.Errorf("ReadDir('.') failed: %v", err)
	}
	if len(rootEntries) < 2 {
		t.Errorf("Expected at least 2 entries in root, got %d", len(rootEntries))
	}
}

func TestBuildAndLoadBinary(t *testing.T) {
	// Create a temporary test directory
	testDir, err := os.MkdirTemp("", "external_embed_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(testDir)

	// Create test file
	testFile := filepath.Join(testDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("Test content"), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Create external embed
	ee, err := New(testDir)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	// Build binary
	binaryPath := filepath.Join(testDir, "assets.bin")
	if err := ee.BuildBinary(binaryPath); err != nil {
		t.Fatalf("BuildBinary() failed: %v", err)
	}

	// Load from binary
	loadedEE, err := LoadFromBinary(binaryPath)
	if err != nil {
		t.Fatalf("LoadFromBinary() failed: %v", err)
	}

	// Verify data integrity
	data, err := loadedEE.ReadFile("test.txt")
	if err != nil {
		t.Errorf("ReadFile() failed after loading: %v", err)
	}
	if string(data) != "Test content" {
		t.Errorf("Expected 'Test content', got '%s'", string(data))
	}
}

func TestAssetFileInfo(t *testing.T) {
	// Create test asset
	asset := &Asset{
		Path:     "test.txt",
		FileSize: 42,
		FileTime: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
		DirFlag:  false,
		Data:     []byte("test"),
	}

	// Test FileInfo interface
	if asset.Name() != "test.txt" {
		t.Errorf("Expected Name() to return 'test.txt', got '%s'", asset.Name())
	}

	if asset.Size() != 42 {
		t.Errorf("Expected Size() to return 42, got %d", asset.Size())
	}

	if asset.IsDir() != false {
		t.Errorf("Expected IsDir() to return false, got %t", asset.IsDir())
	}

	if !asset.ModTime().Equal(asset.FileTime) {
		t.Errorf("Expected ModTime() to return the same time")
	}

	// Test directory asset
	dirAsset := &Asset{
		Path:     "testdir",
		FileSize: 0,
		FileTime: time.Now(),
		DirFlag:  true,
		Children: []string{},
	}

	if !dirAsset.IsDir() {
		t.Errorf("Expected IsDir() to return true for directory")
	}

	mode := dirAsset.Mode()
	if mode&os.ModeDir == 0 {
		t.Errorf("Expected Mode() to include directory flag")
	}
}

func TestMapsFolderPackaging(t *testing.T) {
	// Create a temporary maps folder structure
	testDir, err := os.MkdirTemp("", "maps_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(testDir)

	// Create maps folder structure
	mapsDir := filepath.Join(testDir, "maps")
	if err := os.MkdirAll(mapsDir, 0755); err != nil {
		t.Fatalf("Failed to create maps directory: %v", err)
	}

	// Create various map files
	mapFiles := map[string]string{
		"world.json":    `{"name": "World", "size": "large", "type": "overworld"}`,
		"dungeon.json":  `{"name": "Dungeon", "size": "medium", "type": "underground"}`,
		"village.json":  `{"name": "Village", "size": "small", "type": "settlement"}`,
		"forest.json":   `{"name": "Forest", "size": "medium", "type": "wilderness"}`,
		"castle.json":   `{"name": "Castle", "size": "large", "type": "fortress"}`,
		"cave.json":     `{"name": "Cave", "size": "small", "type": "underground"}`,
		"mountain.json": `{"name": "Mountain", "size": "large", "type": "wilderness"}`,
		"desert.json":   `{"name": "Desert", "size": "medium", "type": "wilderness"}`,
		"swamp.json":    `{"name": "Swamp", "size": "small", "type": "wilderness"}`,
		"temple.json":   `{"name": "Temple", "size": "medium", "type": "religious"}`,
	}

	// Create subdirectories
	subDirs := map[string]map[string]string{
		"dungeons": {
			"level1.json": `{"name": "Level 1", "difficulty": "easy", "boss": "Goblin"}`,
			"level2.json": `{"name": "Level 2", "difficulty": "medium", "boss": "Orc"}`,
			"level3.json": `{"name": "Level 3", "difficulty": "hard", "boss": "Dragon"}`,
		},
		"cities": {
			"capital.json": `{"name": "Capital City", "population": 10000, "defense": "high"}`,
			"port.json":    `{"name": "Port Town", "population": 5000, "trade": "major"}`,
			"border.json":  `{"name": "Border Fort", "population": 1000, "military": "yes"}`,
		},
		"wilderness": {
			"forest_clearing.json": `{"name": "Forest Clearing", "resources": "wood", "danger": "low"}`,
			"mountain_pass.json":   `{"name": "Mountain Pass", "resources": "stone", "danger": "medium"}`,
			"river_ford.json":      `{"name": "River Ford", "resources": "water", "danger": "low"}`,
		},
	}

	// Create main map files
	for filename, content := range mapFiles {
		filePath := filepath.Join(mapsDir, filename)
		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to write map file %s: %v", filename, err)
		}
	}

	// Create subdirectory files
	for subDirName, files := range subDirs {
		subDirPath := filepath.Join(mapsDir, subDirName)
		if err := os.MkdirAll(subDirPath, 0755); err != nil {
			t.Fatalf("Failed to create subdirectory %s: %v", subDirName, err)
		}

		for filename, content := range files {
			filePath := filepath.Join(subDirPath, filename)
			if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
				t.Fatalf("Failed to write subdirectory file %s: %v", filename, err)
			}
		}
	}

	// Test 1: Create package from maps folder
	t.Log("=== Testing Maps Folder Packaging ===")

	ee, err := New(mapsDir)
	if err != nil {
		t.Fatalf("New() failed for maps folder: %v", err)
	}

	t.Logf("Created package with %d assets", len(ee.assets))

	// Test 2: Build binary package
	binaryPath := filepath.Join(testDir, "maps_package.bin")
	if err := ee.BuildBinary(binaryPath); err != nil {
		t.Fatalf("BuildBinary() failed: %v", err)
	}

	t.Logf("Built binary package: %s", binaryPath)

	// Test 3: Load and read the package
	loadedEE, err := LoadFromBinary(binaryPath)
	if err != nil {
		t.Fatalf("LoadFromBinary() failed: %v", err)
	}

	t.Logf("Loaded package with %d assets", len(loadedEE.assets))

	// Test 4: Verify all files can be read
	expectedFiles := []string{
		"world.json", "dungeon.json", "village.json", "forest.json", "castle.json",
		"cave.json", "mountain.json", "desert.json", "swamp.json", "temple.json",
		"dungeons/level1.json", "dungeons/level2.json", "dungeons/level3.json",
		"cities/capital.json", "cities/port.json", "cities/border.json",
		"wilderness/forest_clearing.json", "wilderness/mountain_pass.json", "wilderness/river_ford.json",
	}

	for _, filename := range expectedFiles {
		data, err := loadedEE.ReadFile(filename)
		if err != nil {
			t.Errorf("Failed to read %s: %v", filename, err)
			continue
		}
		t.Logf("Successfully read %s (%d bytes)", filename, len(data))
	}

	// Test 5: Verify directory structure
	expectedDirs := []string{".", "dungeons", "cities", "wilderness"}
	for _, dirname := range expectedDirs {
		entries, err := loadedEE.ReadDir(dirname)
		if err != nil {
			t.Errorf("Failed to read directory %s: %v", dirname, err)
			continue
		}
		t.Logf("Directory %s contains %d entries", dirname, len(entries))
	}

	// Test 6: Verify specific file content
	worldData, err := loadedEE.ReadFile("world.json")
	if err != nil {
		t.Errorf("Failed to read world.json: %v", err)
	} else {
		expectedContent := `{"name": "World", "size": "large", "type": "overworld"}`
		if string(worldData) != expectedContent {
			t.Errorf("world.json content mismatch. Expected: %s, Got: %s", expectedContent, string(worldData))
		}
	}

	// Test 7: Test filesystem interface
	fsys := loadedEE.EmbedFS()
	file, err := fsys.Open("dungeons/level2.json")
	if err != nil {
		t.Errorf("Failed to open file through filesystem: %v", err)
	} else {
		fileInfo, err := file.Stat()
		if err != nil {
			t.Errorf("Failed to stat file: %v", err)
		} else {
			t.Logf("File opened through filesystem: %s (size: %d)", fileInfo.Name(), fileInfo.Size())
		}
		file.Close()
	}
}

func TestRecursiveFolderPackingWithFlags(t *testing.T) {
	// Create a temporary test directory with various file types
	testDir, err := os.MkdirTemp("", "recursive_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(testDir)

	// Create a complex folder structure
	createTestStructure(t, testDir)

	// Debug: List what was actually created
	t.Log("=== Debug: Files created in test directory ===")
	err = filepath.Walk(testDir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relPath, _ := filepath.Rel(testDir, path)
		if relPath != "." {
			t.Logf("Created: %s (dir: %t, hidden: %t, temp: %t, backup: %t)",
				relPath, info.IsDir(),
				isHidden(relPath),
				isTemp(relPath),
				isBackup(relPath))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Failed to walk test directory: %v", err)
	}

	// Test packing with different flags
	tests := []struct {
		name          string
		includeHidden bool
		includeTemp   bool
		expectedCount int
		description   string
	}{
		{
			name:          "Default packing (exclude hidden and temp)",
			includeHidden: false,
			includeTemp:   false,
			expectedCount: 12, // main files + directories, excluding hidden, temp, and backup
			description:   "Should exclude hidden files, temp files, and backup files",
		},
		{
			name:          "Include hidden files",
			includeHidden: true,
			includeTemp:   false,
			expectedCount: 13, // main + hidden, excluding temp and backup
			description:   "Should include hidden files but exclude temp and backup files",
		},
		{
			name:          "Include temp files",
			includeHidden: false,
			includeTemp:   true,
			expectedCount: 13, // main + temp, excluding hidden and backup
			description:   "Should include temp files but exclude hidden and backup files",
		},
		{
			name:          "Include all files",
			includeHidden: true,
			includeTemp:   true,
			expectedCount: 14, // main + hidden + temp, excluding backup
			description:   "Should include hidden and temp files but exclude backup files",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create external embed with flags
			ee, err := NewWithFlags(testDir, PackFlags{
				IncludeHidden: tt.includeHidden,
				IncludeTemp:   tt.includeTemp,
			})
			if err != nil {
				t.Fatalf("NewWithFlags() failed: %v", err)
			}

			actualCount := len(ee.assets)
			if actualCount != tt.expectedCount {
				t.Errorf("Expected %d assets, got %d. %s", tt.expectedCount, actualCount, tt.description)
			}

			t.Logf("Test '%s': Found %d assets (expected %d)", tt.name, actualCount, tt.expectedCount)

			// Debug: List what assets were actually collected
			t.Logf("Assets collected for '%s':", tt.name)
			for path, asset := range ee.assets {
				t.Logf("  %s (dir: %t, size: %d)", path, asset.DirFlag, asset.FileSize)
			}

			// Verify specific files based on flags
			if tt.includeHidden {
				if _, err := ee.ReadFile(".hidden_file"); err != nil {
					t.Errorf("Hidden file should be included when flag is set: %v", err)
				}
			} else {
				if _, err := ee.ReadFile(".hidden_file"); err == nil {
					t.Errorf("Hidden file should be excluded when flag is not set")
				}
			}

			if tt.includeTemp {
				if _, err := ee.ReadFile("temp_file.tmp"); err != nil {
					t.Errorf("Temp file should be included when flag is set: %v", err)
				}
			} else {
				if _, err := ee.ReadFile("temp_file.tmp"); err == nil {
					t.Errorf("Temp file should be excluded when flag is not set")
				}
			}

			// Build and load binary to verify persistence
			binaryPath := filepath.Join(testDir, "test_package.bin")
			if err := ee.BuildBinary(binaryPath); err != nil {
				t.Fatalf("BuildBinary() failed: %v", err)
			}

			loadedEE, err := LoadFromBinary(binaryPath)
			if err != nil {
				t.Fatalf("LoadFromBinary() failed: %v", err)
			}

			if len(loadedEE.assets) != actualCount {
				t.Errorf("Binary loading failed: expected %d assets, got %d", actualCount, len(loadedEE.assets))
			}

			// Clean up binary file
			os.Remove(binaryPath)
		})
	}
}

// Helper function to create a complex test folder structure
func createTestStructure(t *testing.T, baseDir string) {
	// Create main files
	files := map[string]string{
		"main.txt":      "Main content",
		"config.json":   `{"setting": "value"}`,
		"data.csv":      "col1,col2\nval1,val2",
		"temp_file.tmp": "Temporary content",
		".hidden_file":  "Hidden content",
		"~backup_file":  "Backup content",
	}

	for filename, content := range files {
		filePath := filepath.Join(baseDir, filename)
		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create file %s: %v", filename, err)
		}
	}

	// Create subdirectories
	subDirs := map[string]map[string]string{
		"docs": {
			"readme.md":  "# Documentation",
			"api.md":     "# API Reference",
			".gitignore": "*.tmp\n*.log",
		},
		"src": {
			"main.go":  "package main\n\nfunc main() {\n\tprintln(\"Hello\")\n}",
			"utils.go": "package main\n\nfunc helper() {\n\t// helper function\n}",
			"test.go":  "package main\n\nfunc TestHelper() {\n\t// test function\n}",
		},
	}

	for subDirName, files := range subDirs {
		subDirPath := filepath.Join(baseDir, subDirName)
		if err := os.MkdirAll(subDirPath, 0755); err != nil {
			t.Fatalf("Failed to create subdirectory %s: %v", subDirName, err)
		}

		for filename, content := range files {
			filePath := filepath.Join(subDirPath, filename)
			if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
				t.Fatalf("Failed to create subdirectory file %s: %v", filename, err)
			}
		}
	}
}
