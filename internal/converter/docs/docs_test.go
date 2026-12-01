package docs_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lizzardsh/lzfc-file-converter/internal/converter"
	_ "github.com/lizzardsh/lzfc-file-converter/internal/converter/docs"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

func TestTXTDOCXRoundTrip(t *testing.T) {
	dir := t.TempDir()
	txtPath := filepath.Join(dir, "notes.txt")
	content := "First line & <special>\n\tTabbed line\n\nUnicode: Ankara Istanbul"
	if err := os.WriteFile(txtPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	docxPath, err := converter.ConvertFile(txtPath, "docx")
	if err != nil {
		t.Fatalf("TXT->DOCX failed: %v", err)
	}
	if filepath.Base(docxPath) != "notes.docx" {
		t.Fatalf("unexpected docx name: %s", docxPath)
	}

	txtBackPath, err := converter.ConvertFile(docxPath, "txt")
	if err != nil {
		t.Fatalf("DOCX->TXT failed: %v", err)
	}
	// Original notes.txt must not be overwritten.
	if filepath.Base(txtBackPath) != "notes (1).txt" {
		t.Fatalf("expected notes (1).txt, got %s", txtBackPath)
	}

	gotBytes, err := os.ReadFile(txtBackPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotBytes) != content {
		t.Fatalf("round-trip mismatch:\ngot:  %q\nwant: %q", string(gotBytes), content)
	}
}

func TestUTF16TXTAndPDFConversions(t *testing.T) {
	dir := t.TempDir()
	txtPath := filepath.Join(dir, "win.txt")

	enc := unicode.UTF16(unicode.LittleEndian, unicode.ExpectBOM).NewEncoder()
	utf16Bytes, _, err := transform.Bytes(enc, []byte("Hello Windows 11\nSecond paragraph line"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(txtPath, utf16Bytes, 0o644); err != nil {
		t.Fatal(err)
	}

	pdfPath, err := converter.ConvertFile(txtPath, "pdf")
	if err != nil {
		t.Fatalf("TXT->PDF failed: %v", err)
	}
	rawPDF, err := os.ReadFile(pdfPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(rawPDF, []byte("%PDF-")) {
		t.Fatalf("output is not a valid PDF header")
	}

	extractedTXT, err := converter.ConvertFile(pdfPath, "txt")
	if err != nil {
		t.Fatalf("PDF->TXT failed: %v", err)
	}
	got, err := os.ReadFile(extractedTXT)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "Hello") || !strings.Contains(string(got), "Second") {
		t.Fatalf("PDF->TXT missed expected text, got: %q", string(got))
	}

	docxFromPDF, err := converter.ConvertFile(pdfPath, "docx")
	if err != nil {
		t.Fatalf("PDF->DOCX failed: %v", err)
	}
	if info, err := os.Stat(docxFromPDF); err != nil || info.Size() == 0 {
		t.Fatalf("PDF->DOCX produced invalid output: %v", err)
	}
}

func TestRejectsBinaryTXTAndCorruptDOCX(t *testing.T) {
	dir := t.TempDir()
	binTXT := filepath.Join(dir, "bad.txt")
	if err := os.WriteFile(binTXT, []byte{0x00, 0x01, 0x02, 0x03}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := converter.ConvertFile(binTXT, "pdf"); err == nil {
		t.Fatal("expected binary .txt to be rejected")
	}
	if _, err := os.Stat(filepath.Join(dir, "bad.pdf")); !os.IsNotExist(err) {
		t.Fatal("failed conversion left behind bad.pdf")
	}

	badDOCX := filepath.Join(dir, "bad.docx")
	if err := os.WriteFile(badDOCX, []byte("not a zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := converter.ConvertFile(badDOCX, "txt"); err == nil {
		t.Fatal("expected corrupt .docx to be rejected")
	}
}
