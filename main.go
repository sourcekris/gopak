package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/sewid/gopak/pak"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	command := os.Args[1]
	switch command {
	case "list":
		listCmd(os.Args[2:])
	case "extract":
		extractCmd(os.Args[2:])
	case "create":
		createCmd(os.Args[2:])
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Usage: gopak <command> [args]")
	fmt.Println("Commands:")
	fmt.Println("  list <pak-file>              List files in archive")
	fmt.Println("  extract <pak-file> <dir>    Extract files to directory")
	fmt.Println("  create <pak-file> <dir>     Create archive from directory")
}

func listCmd(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: gopak list <pak-file>")
		return
	}
	pakPath := args[0]

	archive, err := pak.Open(pakPath)
	if err != nil {
		log.Fatalf("Error opening archive: %v", err)
	}
	defer archive.Close()

	fmt.Printf("Archive: %s\n", pakPath)
	fmt.Printf("Number of entries: %d\n", len(archive.Entries))
	fmt.Printf("%-56s %-10s %-10s\n", "Name", "Offset", "Size")
	fmt.Println(strings.Repeat("-", 78))
	for _, entry := range archive.Entries {
		fmt.Printf("%-56s %-10d %-10d\n", entry.Name, entry.Offset, entry.Size)
	}
}

func extractCmd(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: gopak extract <pak-file> <dir>")
		return
	}

	pakPath := args[0]
	extractDir := args[1]

	archive, err := pak.Open(pakPath)
	if err != nil {
		log.Fatalf("Error opening archive: %v", err)
	}
	defer archive.Close()

	if err := os.MkdirAll(extractDir, 0755); err != nil {
		log.Fatalf("Error creating extract directory: %v", err)
	}

	for _, entry := range archive.Entries {
		destPath := filepath.Join(extractDir, entry.Name)
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			log.Fatalf("Error creating subdirectory: %v", err)
		}

		fmt.Printf("Extracting %s...\n", entry.Name)
		if err := archive.ExtractToFile(entry, destPath); err != nil {
			log.Printf("Error extracting %s: %v", entry.Name, err)
		}
	}
	fmt.Println("Extraction complete.")
}

func createCmd(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: gopak create <pak-file> <dir>")
		return
	}

	pakPath := args[0]
	srcDir := args[1]

	files := make(map[string]string)
	err := filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			relPath, err := filepath.Rel(srcDir, path)
			if err != nil {
				return err
			}
			// Quake uses forward slashes in PAK names
			name := filepath.ToSlash(relPath)
			if len(name) >= pak.MaxNameLength {
				return fmt.Errorf("filename too long: %s", name)
			}
			files[name] = path
		}
		return nil
	})

	if err != nil {
		log.Fatalf("Error scanning source directory: %v", err)
	}

	fmt.Printf("Creating archive %s with %d files...\n", pakPath, len(files))
	if err := pak.Create(pakPath, files); err != nil {
		log.Fatalf("Error creating archive: %v", err)
	}
	fmt.Println("Creation complete.")
}
