package image

import (
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"os"

	"github.com/lizzardsh/lzfc-file-converter/internal/converter"
)

const defaultJPEGQuality = 92

func init() {
	converter.Register("png", "jpg", pngToJPG)
	converter.Register("jpg", "png", jpgToPNG)
}

func pngToJPG(src *os.File, _ int64, out io.Writer) error {
	img, format, err := image.Decode(src)
	if err != nil {
		return fmt.Errorf("decode PNG: %w", err)
	}
	if format != "png" {
		return fmt.Errorf("expected PNG image, got %s", format)
	}

	// Flatten alpha transparency onto white because JPEG has no alpha channel.
	b := img.Bounds()
	opaque := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(opaque, opaque.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(opaque, opaque.Bounds(), img, b.Min, draw.Over)

	if err := jpeg.Encode(out, opaque, &jpeg.Options{Quality: defaultJPEGQuality}); err != nil {
		return fmt.Errorf("encode JPG: %w", err)
	}
	return nil
}

func jpgToPNG(src *os.File, _ int64, out io.Writer) error {
	img, format, err := image.Decode(src)
	if err != nil {
		return fmt.Errorf("decode JPG: %w", err)
	}
	if format != "jpeg" {
		return fmt.Errorf("expected JPEG image, got %s", format)
	}

	if err := png.Encode(out, img); err != nil {
		return fmt.Errorf("encode PNG: %w", err)
	}
	return nil
}
