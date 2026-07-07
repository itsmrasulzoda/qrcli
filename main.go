// Command qrcli — a console utility for generating and decoding QR codes.
//
// Usage:
//
//	qrcli generate -text "https://example.com" -out qrcode.png -size 256
//	qrcli decode -file qrcode.png
package main

import (
	"flag"
	"fmt"
	"os"

	"qrcli/qr"
)

func main() {
	if len(os.Args) < 2 {
		printRootUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "generate":
		runGenerate(os.Args[2:])
	case "decode":
		runDecode(os.Args[2:])
	case "-h", "--help", "help":
		printRootUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %q\n\n", os.Args[1])
		printRootUsage()
		os.Exit(1)
	}
}

// printRootUsage prints the top-level usage help for the utility.
func printRootUsage() {
	fmt.Println(`qrcli — QR Code Generation and Decoding Tool

Usage:
  qrcli <command> [flags]

Commands:
  generate    Generate a QR code from text and save it as a PNG file
  decode      Decode text from a QR code image

For help on a specific command, use:
  qrcli generate -h
  qrcli decode -h`)
}

// runGenerate handles the "generate" subcommand.
func runGenerate(args []string) {
	fs := flag.NewFlagSet("generate", flag.ExitOnError)

	text := fs.String("text", "", "Text or URL to encode into the QR code (required)")
	out := fs.String("out", "qrcode.png", "Path to the output .png file")
	size := fs.Int("size", 256, "Image size in pixels (width and height)")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage: qrcli generate -text "<text>" [-out qrcode.png] [-size 256]

Flags:`)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}

	if *text == "" {
		fmt.Fprintln(os.Stderr, "Error: the -text flag is required and cannot be empty.")
		fs.Usage()
		os.Exit(1)
	}

	if err := qr.Generate(*text, *out, *size); err != nil {
		fmt.Fprintf(os.Stderr, "Error generating QR code: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("QR code successfully saved to file: %s\n\n", *out)

	// Bonus feature: print the QR code directly to the terminal as ASCII art.
	art, err := qr.ASCII(*text)
	if err != nil {
		// The file was already saved successfully, so an ASCII-rendering
		// error is treated as non-fatal — we just warn the user.
		fmt.Fprintf(os.Stderr, "Warning: failed to render ASCII art: %v\n", err)
		return
	}
	fmt.Println(art)
}

// runDecode handles the "decode" subcommand.
func runDecode(args []string) {
	fs := flag.NewFlagSet("decode", flag.ExitOnError)

	file := fs.String("file", "", "Path to the QR code image file (required)")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage: qrcli decode -file <image_path>

Flags:`)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}

	if *file == "" {
		fmt.Fprintln(os.Stderr, "Error: the -file flag is required and cannot be empty.")
		fs.Usage()
		os.Exit(1)
	}

	text, err := qr.Decode(*file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding QR code: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(text)
}