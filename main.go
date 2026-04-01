package main

import (
	"fmt"
	"os"
	"strings"
)

const reset = "\033[0m"

func main() {

	var input string
	var color string
	var substring string

	// ✅ Handle arguments
	if len(os.Args) == 2 {
		// normal mode
		input = os.Args[1]

	} else if len(os.Args) == 3 && strings.HasPrefix(os.Args[1], "--color=") {
		// color mode
		color = strings.TrimPrefix(os.Args[1], "--color=")
		input = os.Args[2]

	} else if len(os.Args) == 4 && strings.HasPrefix(os.Args[1], "--color=") {
		color = strings.TrimPrefix(os.Args[1], "--color=")
		substring = os.Args[2]
		input = os.Args[3]

	} else {
		fmt.Println("Usage: go run . [OPTION] [STRING]")
		return
	}

	// ✅ Read banner file
	data, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("Error Reading file:", err)
		return
	}

	// ✅ Split file into lines
	lines := strings.Split(string(data), "\n")

	// ✅ Generate ASCII
	result := printASCII(input, lines, color, substring)

	// ✅ Print result
	fmt.Print(result)
}

// ✅ Convert color string to ANSI code (supports RGB)
func getColorCode(color string) string {
	color = strings.ToLower(color)

	// 🎨 RGB support: rgb(255,165,0)
	if strings.HasPrefix(color, "rgb(") && strings.HasSuffix(color, ")") {
		values := strings.TrimSuffix(strings.TrimPrefix(color, "rgb("), ")")
		parts := strings.Split(values, ",")

		if len(parts) == 3 {
			r := strings.TrimSpace(parts[0])
			g := strings.TrimSpace(parts[1])
			b := strings.TrimSpace(parts[2])

			return fmt.Sprintf("\033[38;2;%s;%s;%sm", r, g, b)
		}
	}

	// 🎨 Basic colors
	switch color {
	case "black":
		return "\033[30m"
	case "red":
		return "\033[31m"
	case "green":
		return "\033[32m"
	case "yellow":
		return "\033[33m"
	case "blue":
		return "\033[34m"
	case "purple":
		return "\033[35m"
	case "cyan":
		return "\033[36m"
	case "white":
		return "\033[37m"
	case "orange":
        return "\033[38;2;255;165;0m"
	default:
		return ""
	}
}

// ✅ ASCII generator with optional color
func printASCII(input string, lines []string, color string, substring string) string{

	// Handle only "\n"
	if strings.ReplaceAll(input, "\\n", "") == "" {
		count := len(input) / 2
		return strings.Repeat("\n", count)
	}

	var output strings.Builder
	userInput := strings.Split(input, "\\n")

	colorCode := getColorCode(color)

	for _, word := range userInput {
		if word != "" {
			for row := 0; row < 8; row++ {
				for i := 0; i < len(word); i++ {
					char := word[i]

					index := (int(char)-32)*9 + 1 + row

					if index < 0 || index >= len(lines) {
						continue
					}

					part := lines[index]

					// 🎨 Apply color if provided
					if substring != "" && i+len(substring) <= len(word) && word[i:i+len(substring)] == substring {
						for j := 0; j < len(substring); j++ {
							c := word[i+j]
							idx := (int(c)-32)*9 + 1 + row
							if idx >= 0 && idx < len(lines) {
								output.WriteString(colorCode + lines[idx] + reset)
							}
						}
						i += len(substring) - 1

					} else {

						if colorCode != "" && substring == "" {
							output.WriteString(colorCode + part + reset)
					} else {
						output.WriteString(part)
					}
				}
			}
			output.WriteString("\n")
		}
	} else {
		output.WriteString("\n")	
	}
}

return output.String()
}