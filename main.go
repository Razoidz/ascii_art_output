package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Define output flag
	var outputfile string
	flag.StringVar(&outputfile, "output", "", "output the ascii character to the file defined")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 || len(args) > 2 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
		fmt.Println("EX: go run . --output=<fileName.txt> something standard")
		return
	}

	input := args[0]
	bannerFile := "standard.txt"
	if len(args) == 2 {
		bannerFile = args[1]
		if !strings.HasSuffix(bannerFile, ".txt") {
			bannerFile += ".txt"
		}
	}

	// Load banner file
	data, err := os.ReadFile(bannerFile)
	if err != nil {
		fmt.Println("Error reading banner file:", err)
		return
	}

	banner := strings.ReplaceAll(string(data), "\r", "")
	bannerLines := strings.Split(banner, "\n")

	// Split input on \n (escaped newlines)
	lines := strings.Split(input, "\\n")

	var output string
	for _, line := range lines {
		if input == ""{
		return
	}
		if line == "" {
			output += "\n"
			continue
		}
		
		for row := 1; row < 9; row++ { // banner height = 8
			for _, ch := range line {
				if ch < 32 || ch > 126 {
					fmt.Printf("Error: unsupported character %q\n", ch)
					return
				}
				
				start := (int(ch) - 32) * 9
				output += bannerLines[start+row]
				
			}
			
			output += "\n"
			
		}
	}

	// Decide where to print
	if outputfile == "" {
		fmt.Print(output) // terminal output
	} else {
		err = os.WriteFile(outputfile, []byte(output), 0644)
		if err != nil {
			fmt.Println("Error writing file:", err)
			return
		}
	}
}