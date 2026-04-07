package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestAsciiOutputFiles(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		expectFile string
		expectText string
		cliOnly    bool // true for CLI usage check
	}{
		{
			name:       "Test00_cli_usage",
			args:       []string{}, // no args triggers usage
			expectFile: "",
			expectText: "Usage: go run . [OPTION] [STRING] [BANNER]",
			cliOnly:    true,
		},
		{
			name:       "Test01_hello_standard",
			args:       []string{"--output=test01.txt", "hello", "standard"},
			expectFile: "test01.txt",
			expectText: "_              _   _",
		},
		{
			name:       "Test02_123_standard",
			args:       []string{"--output=test02.txt", "123 -> #$%", "standard"},
			expectFile: "test02.txt",
			expectText: "__             _  _",
		},
		{
			name:       "Test03_432_shadow",
			args:       []string{"--output=test03.txt", "432 -> #$%&@", "shadow"},
			expectFile: "test03.txt",
			expectText: "_|  _|   _|_|_|",
		},
		{
			name:       "Test04_There_shadow",
			args:       []string{"--output=test04.txt", "There", "shadow"},
			expectFile: "test04.txt",
			expectText: "_|_|_|_|_| _|",
		},
		{
			name:       "Test05_123_thinkertoy",
			args:       []string{"--output=test05.txt", `123 -> "#$%@`, "thinkertoy"},
			expectFile: "test05.txt",
			expectText: "o o         | |",
		},
		{
			name:       "Test06_2_you_thinkertoy",
			args:       []string{"--output=test06.txt", "2 you", "thinkertoy"},
			expectFile: "test06.txt",
			expectText: "--",
		},
		{
			name:       "Test07_Long_standard",
			args:       []string{"--output=test07.txt", "Testing long output!", "standard"},
			expectFile: "test07.txt",
			expectText: "_______                _     _",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.cliOnly {
				// Capture stdout
				cmd := exec.Command("go", append([]string{"run", "."}, tt.args...)...)
				var stdout bytes.Buffer
				cmd.Stdout = &stdout
				cmd.Stderr = &stdout
				err := cmd.Run()
				if err != nil {
					t.Fatalf("Execution failed: %v", err)
				}

				output := stdout.String()
				if !strings.Contains(output, tt.expectText) {
					t.Errorf("Expected CLI usage output to contain %q\nGot:\n%s", tt.expectText, output)
				}
				return
			}

			// Remove previous test file if exists
			_ = os.Remove(tt.expectFile)

			// Run the program
			cmd := exec.Command("go", append([]string{"run", "."}, tt.args...)...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("Execution failed: %v, output: %s", err, string(out))
			}

			// Check the file exists
			data, err := os.ReadFile(tt.expectFile)
			if err != nil {
				t.Fatalf("Could not read file %s: %v", tt.expectFile, err)
			}

			content := string(data)
			if !strings.Contains(content, tt.expectText) {
				t.Errorf("File %s content mismatch. Expected to contain: %q\nGot:\n%s", tt.expectFile, tt.expectText, content)
			}

			// Cleanup
			_ = os.Remove(tt.expectFile)
		})
	}
}