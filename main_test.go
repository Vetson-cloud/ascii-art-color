package main

import (
	"strings"
	"testing"
)

// helper to count lines
func lineCount(s string) int {
	if s == "" {
		return 0
	}

	// split the strings into lines using newline
	lines := strings.Split(s, "\n")

	// remove last empty line caused by final \n
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	return len(lines)
}

// Function takes: s → output text, color → color name, Returns: true or false
func containsANSI(s, color string) bool {
	return strings.Contains(s, getColorCode(color))
}

// This is the test function, Go will automatically run it when you do: "go test"
func TestPrintASCII(t *testing.T) {

	// create fake banner lines (same size as real banner)
	mockBanner := make([]string, 9*95)

	// loop through all indexes
	for i := range mockBanner {
		mockBanner[i] = "X"
	}
