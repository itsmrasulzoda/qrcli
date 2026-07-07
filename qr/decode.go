package qr

import (
	"fmt"
	"image"
	_ "image/jpeg" // registers the JPEG decoder
	_ "image/png"  // registers the PNG decoder
	"os"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

// Decode reads the image at filePath, recognizes a QR code in it, and
// returns the text encoded in that QR code.
//
// Note: decoding is done using github.com/makiuchi-d/gozxing (a Go port
// of ZXing), specifically its gozxing/qrcode subpackage — this is the
// current, actively maintained library for QR-code decoding in the Go
// ecosystem.
func Decode(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("file %q not found", filePath)
		}
		return "", fmt.Errorf("failed to open file %q: %w", filePath, err)
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return "", fmt.Errorf("failed to decode image %q (PNG and JPEG are supported): %w", filePath, err)
	}

	bitmap, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", fmt.Errorf("failed to prepare image for recognition: %w", err)
	}

	reader := qrcode.NewQRCodeReader()
	result, err := reader.Decode(bitmap, nil)
	if err != nil {
		return "", fmt.Errorf("failed to recognize any QR code in the image: %w", err)
	}

	return result.GetText(), nil
}