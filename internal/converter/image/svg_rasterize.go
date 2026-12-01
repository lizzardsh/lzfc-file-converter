package image

import (
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"

	"github.com/lizzardsh/lzfc-file-converter/internal/converter"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

const (
	defaultSVGSize = 512
	maxRasterDim   = 8192
)

func init() {
	converter.Register("svg", "png", func(src *os.File, _ int64, out io.Writer) error {
		return rasterizeSVG(src, out, "png")
	})
	converter.Register("svg", "jpg", func(src *os.File, _ int64, out io.Writer) error {
		return rasterizeSVG(src, out, "jpg")
	})
}

// rasterizeSVG renders vector SVG paths onto a pixel canvas.
// shortcut: relies on oksvg (partial SVG 2.0 subset; filters/embedded fonts may be skipped), upgrade to resvg/C-binding if full SVG spec is required.
func rasterizeSVG(src *os.File, out io.Writer, target string) error {
	icon, err := oksvg.ReadIconStream(src)
	if err != nil {
		return fmt.Errorf("parse SVG: %w", err)
	}
	if len(icon.SVGPaths) == 0 && icon.ViewBox.W <= 0 && icon.ViewBox.H <= 0 {
		return fmt.Errorf("invalid or empty SVG document")
	}

	w := int(math.Ceil(icon.ViewBox.W))
	h := int(math.Ceil(icon.ViewBox.H))
	if w <= 0 || h <= 0 {
		w, h = defaultSVGSize, defaultSVGSize
	}
	if w > maxRasterDim || h > maxRasterDim {
		scale := math.Min(float64(maxRasterDim)/float64(w), float64(maxRasterDim)/float64(h))
		w = max(1, int(math.Round(float64(w)*scale)))
		h = max(1, int(math.Round(float64(h)*scale)))
	}

	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	if target == "jpg" {
		draw.Draw(rgba, rgba.Bounds(), image.White, image.Point{}, draw.Src)
	}

	icon.SetTarget(0, 0, float64(w), float64(h))
	scanner := rasterx.NewScannerGV(w, h, rgba, rgba.Bounds())
	dasher := rasterx.NewDasher(w, h, scanner)
	icon.Draw(dasher, 1.0)

	switch target {
	case "png":
		if err := png.Encode(out, rgba); err != nil {
			return fmt.Errorf("encode PNG: %w", err)
		}
	case "jpg":
		if err := jpeg.Encode(out, rgba, &jpeg.Options{Quality: defaultJPEGQuality}); err != nil {
			return fmt.Errorf("encode JPG: %w", err)
		}
	default:
		return fmt.Errorf("unsupported raster target: %s", target)
	}
	return nil
}
