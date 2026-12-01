package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIConvertAndTargets(t *testing.T) {
	dir := t.TempDir()
	txt := filepath.Join(dir, "doc.txt")
	if err := os.WriteFile(txt, []byte("hello cli"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	if code := run([]string{"targets", txt}, &out, &errBuf); code != 0 {
		t.Fatalf("targets exited %d: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "pdf") || !strings.Contains(out.String(), "docx") {
		t.Fatalf("unexpected targets output: %q", out.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"convert", "--to", "docx", txt}, &out, &errBuf); code != 0 {
		t.Fatalf("convert exited %d: %s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "doc.docx")); err != nil {
		t.Fatalf("expected doc.docx: %v", err)
	}

	// Unsupported target must return non-zero exit code.
	if code := run([]string{"convert", "--to", "png", txt}, &out, &errBuf); code == 0 {
		t.Fatal("expected non-zero exit code for invalid conversion")
	}
}
