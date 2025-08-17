package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"external_embed"
)

func main() {
	// Define command line flags
	var (
		inputDir      = flag.String("input", "", "Input directory to pack (required)")
		outputFile    = flag.String("output", "", "Output binary file (required)")
		includeHidden = flag.Bool("hidden", false, "Include hidden files (starting with .)")
		includeTemp   = flag.Bool("temp", false, "Include temporary files (.tmp, .temp)")
		includeBackup = flag.Bool("backup", false, "Include backup files (starting with ~)")
		verbose       = flag.Bool("verbose", false, "Verbose output")
		help          = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	// Show help if requested
	if *help {
		showHelp()
		return
	}

	// Validate required arguments
	if *inputDir == "" || *outputFile == "" {
		fmt.Fprintf(os.Stderr, "Error: Both -input and -output are required\n\n")
		showHelp()
		os.Exit(1)
	}

	// Check if input directory exists
	if _, err := os.Stat(*inputDir); os.IsNotExist(err) {
		log.Fatalf("Input directory does not exist: %s", *inputDir)
	}

	// Create packing flags
	flags := external_embed.PackFlags{
		IncludeHidden: *includeHidden,
		IncludeTemp:   *includeTemp,
		IncludeBackup: *includeBackup,
	}

	if *verbose {
		fmt.Printf("Packing directory: %s\n", *inputDir)
		fmt.Printf("Output file: %s\n", *outputFile)
		fmt.Printf("Flags: hidden=%t, temp=%t, backup=%t\n",
			flags.IncludeHidden, flags.IncludeTemp, flags.IncludeBackup)
		fmt.Println()
	}

	// Create external embed with flags
	ee, err := external_embed.NewWithFlags(*inputDir, flags)
	if err != nil {
		log.Fatalf("Failed to create external embed: %v", err)
	}

	if *verbose {
		fmt.Printf("Collected %d assets\n", ee.AssetCount())
		fmt.Println("Assets:")
		// Note: We can't list individual assets in verbose mode due to encapsulation
		// but we can show the count and basic info
		fmt.Println("  (Asset details not available in verbose mode)")
		fmt.Println()
	}

	// Build binary file
	if err := ee.BuildBinary(*outputFile); err != nil {
		log.Fatalf("Failed to build binary: %v", err)
	}

	// Get file size
	fileInfo, err := os.Stat(*outputFile)
	if err != nil {
		log.Printf("Warning: Could not get output file size: %v", err)
	} else {
		fmt.Printf("Successfully created binary file: %s (%d bytes)\n", *outputFile, fileInfo.Size())
	}

	// Verify the package can be loaded
	if *verbose {
		fmt.Println("\nVerifying package...")
		loadedEE, err := external_embed.LoadFromBinary(*outputFile)
		if err != nil {
			log.Printf("Warning: Could not verify package: %v", err)
		} else {
			fmt.Printf("Package verified successfully (%d assets)\n", loadedEE.AssetCount())
		}
	}
}

func showHelp() {
	fmt.Printf("Usage: %s [flags] -input <directory> -output <file>\n\n", os.Args[0])
	fmt.Println("Packs a directory recursively into an external binary file.")
	fmt.Println("\nRequired flags:")
	fmt.Println("  -input <dir>     Input directory to pack")
	fmt.Println("  -output <file>   Output binary file path")
	fmt.Println("\nOptional flags:")
	fmt.Println("  -hidden          Include hidden files (starting with .)")
	fmt.Println("  -temp            Include temporary files (.tmp, .temp)")
	fmt.Println("  -backup          Include backup files (starting with ~)")
	fmt.Println("  -verbose         Show detailed output")
	fmt.Println("  -help            Show this help message")
	fmt.Println("\nExamples:")
	fmt.Printf("  %s -input ./assets -output assets.bin\n", os.Args[0])
	fmt.Printf("  %s -input ./maps -output maps.bin -hidden -temp -verbose\n", os.Args[0])
	fmt.Printf("  %s -input ./docs -output docs.bin -backup\n", os.Args[0])
}
