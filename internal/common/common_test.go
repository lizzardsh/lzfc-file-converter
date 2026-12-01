package common

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestNormalizeAndTargets(t *testing.T) {
	if got := NormalizeFormat(" .JPEG "); got != "jpg" {
		t.Fatalf("NormalizeFormat(.JPEG) = %q, want jpg", got)
	}
	if got := FormatFromPath(`C:\Users\demo\pic.PNG`); got != "png" {
		t.Fatalf("FormatFromPath = %q, want png", got)
	}

	if got := ValidTargets("jpeg"); !slices.Equal(got, []string{"png", "svg"}) {
		t.Fatalf("ValidTargets(jpeg) = %v, want [png svg]", got)
	}
	if got := ValidTargets("txt"); !slices.Equal(got, []string{"pdf", "docx"}) {
		t.Fatalf("ValidTargets(txt) = %v, want [pdf docx]", got)
	}
	if got := ValidTargets("zip"); got != nil {
		t.Fatalf("ValidTargets(zip) = %v, want nil", got)
	}

	if CanConvert("png", "png") {
		t.Fatal("CanConvert(png, png) must be false")
	}
	if CanConvert("png", "pdf") {
		t.Fatal("CanConvert(png, pdf) must be false across categories")
	}
	if !CanConvert("jpeg", "png") {
		t.Fatal("CanConvert(jpeg, png) must be true")
	}
}

func TestCreateUniqueFileNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "photo.png")
	if err := os.WriteFile(src, []byte("src"), 0o644); err != nil {
		t.Fatal(err)
	}

	f1, p1, err := CreateUniqueFile(src, "jpg")
	if err != nil {
		t.Fatal(err)
	}
	_ = f1.Close()
	if filepath.Base(p1) != "photo.jpg" {
		t.Fatalf("first path = %s, want photo.jpg", p1)
	}

	f2, p2, err := CreateUniqueFile(src, "jpg")
	if err != nil {
		t.Fatal(err)
	}
	_ = f2.Close()
	if filepath.Base(p2) != "photo (1).jpg" {
		t.Fatalf("second path = %s, want photo (1).jpg", p2)
	}

	f3, p3, err := CreateUniqueFile(src, "jpg")
	if err != nil {
		t.Fatal(err)
	}
	_ = f3.Close()
	if filepath.Base(p3) != "photo (2).jpg" {
		t.Fatalf("third path = %s, want photo (2).jpg", p3)
	}
}
