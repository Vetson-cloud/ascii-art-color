package main

import (
	"strings"
	"testing"
)

// helper to count lines.
func lineCount(s string) int {
	if s == "" {
		return 0
	}

	// split the strings into lines using newline.
	lines := strings.Split(s, "\n")

	// remove last empty line caused by final \n.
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

	tests := []struct {
		name        string
		input       string
		color       string
		expectedLines int
		expectedColor bool
	}{
		{
			name:     "Single letter red",
			input:    "A",
			color: "red",
			expectedLines: 8,
			expectedColor: true,
},
		{
			name:     "Word green",
			input:    "HELLO",
			color: "green",
			expectedLines: 8,
			expectedColor: true,
		},
		{
			name:     "Word no color",
			input:    "WORLD",
			color: "",
			expectedLines: 8,
			expectedColor: false,
		},
		{
			name:     "With newline blue",
			input:    "A\\nB",
			color: "Blue",
			expectedLines: 16,
			expectedColor: true,
		},
		{
			name:     "Only newline",
			input:    "\\n",
			color: "green",
			expectedLines: 1,
			expectedColor: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			result := printASCII(tt.input, mockBanner, tt.color, "")

			lines := lineCount(result)

			if lines != tt.expectedLines {
				t.Errorf("expected %d lines but got %d", tt.expectedLines, lines)
			}

			if tt.expectedColor {
			if !containsANSI(result, tt.color) {
			t.Errorf("expected ANSI color %q in output", tt.color)
			}
		} else {
			if strings.Contains(result, "\033[") {
				t.Errorf("expected no ANSI codes but found some in output")
	}
}
})

}

}


