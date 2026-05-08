package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Reads the given file and returns its contents as a list of lines
func ReadFile(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var originalFileLines []string
	for scanner.Scan() {
		originalFileLines = append(originalFileLines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return originalFileLines, nil
}
func ValidateFile(lines []string) []string {
	if len(lines) < 6 {
		ExitWithError("Not enough lines in the input file")
	}

	// Remove invalid comment lines
	for i := 0; i < len(lines); {
		if strings.HasPrefix(lines[i], "#") && lines[i] != "##start" && lines[i] != "##end" {
			lines = append(lines[:i], lines[i+1:]...)
		} else {
			i++
		}
	}
	CheckUniqueCoordsOrLines(lines)
	return lines
}

// Checks if there are 2 or more dashes in a line
func NoTwoDashes(s []string) {
	for _, line := range s {
		if len(strings.Split(line, "-")) > 2 {
			ExitWithError("Only 1 dash in a line are allowed")
		}
	}
}

// Checks if there are 3 or more spaces in a line
func NoThreeSpaces(s []string) {
	for _, line := range s {
		if len(strings.Split(line, " ")) > 3 {
			ExitWithError("3 or more spaces in a line are not allowed")
		}
	}
}

func CheckUniqueCoordsOrLines(lines []string) {
	coords := make(map[string]bool)
	countCoord := 0
	// Get all the lines with coordinates
	for _, s := range lines {
		if strings.Contains(s, " ") {
			countCoord++
			words := strings.Fields(s)
			coords[words[1]+" "+words[2]] = true
		}
	}
	// Check if the length of the map is equal to the number of lines with coordinates
	if len(coords) != countCoord {
		ExitWithError("Duplicate coordinates or lines")
	}
}

// Checks if room name is correct (name-string x-int y-int)
func IsValidRoom(line string) bool {
	parts := strings.Fields(line)
	if len(parts) != 3 {
		return false
	}
	_, err1 := strconv.Atoi(parts[1])
	_, err2 := strconv.Atoi(parts[2])
	return err1 == nil && err2 == nil
}

// Error handler
func ExitWithError(msg string) {
	fmt.Println("\033[101mERROR: " + msg + "\033[0m")
	os.Exit(1)
}
