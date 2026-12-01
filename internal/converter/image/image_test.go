package image_test

import (
	"bytes"
	"encoding/base64"
	stdimg "image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lizzardsh/lzfc-file-converter/internal/converter"
	_ "github.com/lizzardsh/lzfc-file-converter/internal/converter/image"
)

func createTestPNG(t *testing.T, path string) []byte {
	t.Helper()
	img := stdimg.NewNRGBA(stdimg.Rect(0, 0, 16, 16))
	// (0,0) stays transparent (0,0,0,0); (8,8) is solid red.
	for y := 4; y < 12; y++ {
		for x := 4; x < 12; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 220, G: 20, B: 20, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestRasterRoundTripAndAlphaFlattening(t *testing.T) {
	dir := t.TempDir()
	pngPath := filepath.Join(dir, "sample.png")
	rawPNG := createTestPNG(t, pngPath)

	jpgPath, err := converter.ConvertFile(pngPath, "jpg")
	if err != nil {
		t.Fatalf("PNG->JPG failed: %v", err)
	}
	if filepath.Base(jpgPath) != "sample.jpg" {
		t.Fatalf("unexpected output name: %s", jpgPath)
	}

	// Second conversion must not overwrite sample.jpg.
	jpgPath2, err := converter.ConvertFile(pngPath, "jpeg")
	if err != nil {
		t.Fatalf("second PNG->JPG failed: %v", err)
	}
	if filepath.Base(jpgPath2) != "sample (1).jpg" {
		t.Fatalf("expected unique name sample (1).jpg, got %s", jpgPath2)
	}

	f, err := os.Open(jpgPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decodedJPG, err := jpeg.Decode(f)
	if err != nil {
		t.Fatalf("invalid JPEG output: %v", err)
	}
	if decodedJPG.Bounds().Dx() != 16 || decodedJPG.Bounds().Dy() != 16 {
		t.Fatalf("unexpected JPG bounds: %v", decodedJPG.Bounds())
	}
	// Transparent corner must flatten to white, not black.
	r, g, b, _ := decodedJPG.At(0, 0).RGBA()
	if r>>8 < 245 || g>>8 < 245 || b>>8 < 245 {
		t.Fatalf("transparent pixel flattened to (%d,%d,%d), expected near-white", r>>8, g>>8, b>>8)
	}

	// JPG -> PNG
	outPNG, err := converter.ConvertFile(jpgPath, "png")
	if err != nil {
		t.Fatalf("JPG->PNG failed: %v", err)
	}
	pf, err := os.Open(outPNG)
	if err != nil {
		t.Fatal(err)
	}
	defer pf.Close()
	if _, err := png.Decode(pf); err != nil {
		t.Fatalf("invalid PNG output: %v", err)
	}

	// PNG -> SVG (raster-embedded SVG)
	outSVG, err := converter.ConvertFile(pngPath, "svg")
	if err != nil {
		t.Fatalf("PNG->SVG failed: %v", err)
	}
	svgBytes, err := os.ReadFile(outSVG)
	if err != nil {
		t.Fatal(err)
	}
	svgStr := string(svgBytes)
	if !strings.Contains(svgStr, `viewBox="0 0 16 16"`) || !strings.Contains(svgStr, base64.StdEncoding.EncodeToString(rawPNG)) {
		t.Fatalf("SVG does not properly embed original PNG payload")
	}
}

func TestSVGRasterization(t *testing.T) {
	dir := t.TempDir()
	svgPath := filepath.Join(dir, "shape.svg")
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64">
  <rect x="8" y="8" width="48" height="48" fill="#1e88e5"/>
</svg>`
	if err := os.WriteFile(svgPath, []byte(svg), 0o644); err != nil {
		t.Fatal(err)
	}

	pngOut, err := converter.ConvertFile(svgPath, "png")
	if err != nil {
		t.Fatalf("SVG->PNG failed: %v", err)
	}
	f, err := os.Open(pngOut)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decode rasterized PNG: %v", err)
	}
	if img.Bounds().Dx() != 64 || img.Bounds().Dy() != 64 {
		t.Fatalf("expected 64x64 raster, got %v", img.Bounds())
	}
	// Center pixel should be blue-ish, corner should be transparent.
	_, _, _, ca := img.At(0, 0).RGBA()
	if ca != 0 {
		t.Fatalf("expected transparent corner in SVG->PNG, got alpha=%d", ca)
	}
	_, _, cb, ma := img.At(32, 32).RGBA()
	if ma == 0 || cb>>8 < 180 {
		t.Fatalf("expected blue fill at center, got b=%d a=%d", cb>>8, ma>>8)
	}

	jpgOut, err := converter.ConvertFile(svgPath, "jpg")
	if err != nil {
		t.Fatalf("SVG->JPG failed: %v", err)
	}
	jf, err := os.Open(jpgOut)
	if err != nil {
		t.Fatal(err)
	}
	defer jf.Close()
	jimg, err := jpeg.Decode(jf)
	if err != nil {
		t.Fatalf("decode rasterized JPG: %v", err)
	}
	jr, jg, jb, _ := jimg.At(0, 0).RGBA()
	if jr>>8 < 245 || jg>>8 < 245 || jb>>8 < 245 {
		t.Fatalf("expected white background corner in SVG->JPG, got (%d,%d,%d)", jr>>8, jg>>8, jb>>8)
	}
}

func TestRejectsInvalidImageAndCleansUp(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "fake.png")
	if err := os.WriteFile(fake, []byte("not a png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := converter.ConvertFile(fake, "jpg"); err == nil {
		t.Fatal("expected error for invalid PNG")
	}
	if _, err := os.Stat(filepath.Join(dir, "fake.jpg")); !os.IsNotExist(err) {
		t.Fatal("failed conversion left behind fake.jpg")
	}
}
