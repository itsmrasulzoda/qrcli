// Package qr contains the logic for generating and decoding QR codes.
package qr

import (
	"fmt"

	qrcode "github.com/skip2/go-qrcode"
)

// Generate creates a QR code from the given text and saves it as a PNG
// file at outPath, with the image sized size x size pixels.
func Generate(text, outPath string, size int) error {
	if text == "" {
		return fmt.Errorf("text to encode cannot be empty")
	}
	if size <= 0 {
		return fmt.Errorf("image size must be a positive number, got: %d", size)
	}

	code, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		return fmt.Errorf("failed to generate QR code data: %w", err)
	}

	if err := code.WriteFile(size, outPath); err != nil {
		return fmt.Errorf("failed to save QR code to file %q: %w", outPath, err)
	}

	return nil
}

// ASCII returns an ASCII-art representation of the QR code (black and
// white blocks), suitable for printing directly to a terminal.
func ASCII(text string) (string, error) {
	if text == "" {
		return "", fmt.Errorf("text to encode cannot be empty")
	}

	code, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		return "", fmt.Errorf("failed to generate QR code data: %w", err)
	}

	// ToString(false) renders the code "as is": dark modules on a light background.
	return code.ToString(false), nil
}