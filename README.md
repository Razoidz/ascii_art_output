# ASCII Art Output

A small Go command-line program that renders printable ASCII text as banner art. It includes three banner styles: `standard`, `shadow`, and `thinkertoy`.

## Requirements

- Go 1.22.2 or newer

## Usage

Run the program from the project directory so it can find the banner font files:

```sh
go run . [--output=FILE] "TEXT" [BANNER]
```

`BANNER` is optional and defaults to `standard`. Use `standard`, `shadow`, or `thinkertoy`; the corresponding `.txt` file is loaded from the current directory.

Examples:

```sh
go run . "Hello, world!"
go run . "Hello\\nworld" shadow
go run . --output=result.txt "Hello, world!" thinkertoy
```

The `--output` option writes the generated art to the named file. Without it, the art is printed to the terminal. Use the two-character sequence `\\n` inside the text to start a new line of output. Supported input characters are printable ASCII characters (space through `~`).

## Build

```sh
go build -o ascii-art-output .
./ascii-art-output "Hello, world!"
```

## Project files

- `main.go` — command-line program
- `standard.txt`, `shadow.txt`, `thinkertoy.txt` — banner font data
- `main_test.go` — tests
