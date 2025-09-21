package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// countLetters counts the frequency of each letter in the given text
func countLetters(text string) map[rune]int {
	letterCount := make(map[rune]int)
	
	// Convert to uppercase and count only letters
	for _, char := range strings.ToUpper(text) {
		if unicode.IsLetter(char) {
			letterCount[char]++
		}
	}
	
	return letterCount
}

// processFile reads a file and counts letters in it
func processFile(filePath string) error {
	// Read file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("error reading file %s: %w", filePath, err)
	}
	
	// Count letters
	letterCount := countLetters(string(content))
	
	// Get filename without path
	filename := filepath.Base(filePath)
	
	// Print results in the specified format
	fmt.Printf("%s:\n", filename)
	fmt.Println("----------------")
	fmt.Println("Statistik Huruf:")
	fmt.Println("----------------")
	
	// Sort letters alphabetically for consistent output
	var letters []rune
	for letter := range letterCount {
		letters = append(letters, letter)
	}
	sort.Slice(letters, func(i, j int) bool {
		return letters[i] < letters[j]
	})
	
	// Print letter counts
	for _, letter := range letters {
		fmt.Printf("%c:%d\n", letter, letterCount[letter])
	}
	fmt.Println("----------------")
	fmt.Println()
	
	return nil
}

// processInputsFolder processes all .txt files in the inputs folder
func processInputsFolder() error {
	inputsDir := "inputs"
	
	// Check if inputs directory exists
	if _, err := os.Stat(inputsDir); os.IsNotExist(err) {
		return fmt.Errorf("inputs directory does not exist")
	}
	
	// Read directory contents
	entries, err := os.ReadDir(inputsDir)
	if err != nil {
		return fmt.Errorf("error reading inputs directory: %w", err)
	}
	
	// Filter and process only .txt files
	txtFiles := []fs.DirEntry{}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(entry.Name()), ".txt") {
			txtFiles = append(txtFiles, entry)
		}
	}
	
	if len(txtFiles) == 0 {
		return fmt.Errorf("no .txt files found in inputs directory")
	}
	
	// Process each .txt file
	for _, file := range txtFiles {
		filePath := filepath.Join(inputsDir, file.Name())
		if err := processFile(filePath); err != nil {
			fmt.Printf("Error processing file %s: %v\n", file.Name(), err)
			continue
		}
	}
	
	return nil
}

func main() {
	fmt.Println("Letter Counter Program")
	fmt.Println("======================")
	fmt.Println()
	
	if err := processInputsFolder(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Println("Processing completed successfully!")
}
