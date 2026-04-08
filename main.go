package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {

	if len(os.Args) < 2 || len(os.Args) > 4 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER] \n\nEX: go run . --output=<fileName.txt> something standard")
		os.Exit(1)
	}

	var outputfile string
	flag.StringVar(&outputfile, "output", "", "output the ascii character to the file defined")
	//output := flag.String("output", "", "output the ascii charcter to the file defined")
	flag.Parse()

	args := flag.Args()
	var input string

	bannerFile := "standard.txt"

	input = args[0]

	if len(args) == 2 {
		bannerFile = args[1]
		if !strings.HasSuffix(bannerFile, ".txt") {
			bannerFile += ".txt"
		}
	}

	data, err := os.ReadFile(bannerFile)

	if err != nil {
		fmt.Println("Error reading file", err)
		return
	}

	banner := string(data)

	banner = strings.ReplaceAll(banner, "\r", "")

	bannerTwo := strings.Split(banner, "\n")

	line := strings.Split(input, "\\n")

	var output string
	for i, word := range line {
		if word == "" && i == 0 {
			continue
		}
		if word == "" {
			output += "\n"
			continue
		}
		for i := 1; i < 9; i++ {
			for _, ascii := range word {
				if ascii < 32 || ascii > 126 {
					fmt.Println("user input out of range")
					return
				}

				start := (int(ascii) - 32) * 9
				output += (bannerTwo[start+i])
			}
			output += "\n"

		}

	}
	if outputfile == "" {
		fmt.Print(output) // terminal output
	} else {
		err = os.WriteFile(outputfile, []byte(output), 0644)
		if err != nil {
			fmt.Println("Error writing file", err)
			return
		}
	}
}
