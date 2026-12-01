package docs

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/lizzardsh/lzfc-file-converter/internal/converter"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

func init() {
	converter.Register("txt", "pdf", func(src *os.File, _ int64, out io.Writer) error {
		text, err := readTXT(src)
		if err != nil {
			return err
		}
		return writePDF(text, out)
	})
	converter.Register("txt", "docx", func(src *os.File, _ int64, out io.Writer) error {
		text, err := readTXT(src)
		if err != nil {
			return err
		}
		return writeDOCX(text, out)
	})
}

func readTXT(r io.Reader) (string, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("read TXT: %w", err)
	}
	if len(raw) == 0 {
		return "", nil
	}

	var decoded string
	switch {
	case bytes.HasPrefix(raw, []byte{0xFF, 0xFE}) || bytes.HasPrefix(raw, []byte{0xFE, 0xFF}):
		dec := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder()
		b, _, err := transform.Bytes(dec, raw)
		if err != nil {
			return "", fmt.Errorf("decode UTF-16 TXT: %w", err)
		}
		decoded = string(b)
	default:
		// Strip UTF-8 BOM if present.
		raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
		if bytes.IndexByte(raw, 0) >= 0 {
			return "", errors.New("input file appears to be binary, not plain text")
		}
		if !utf8.Valid(raw) {
			return "", errors.New("input TXT is not valid UTF-8 or UTF-16 text")
		}
		decoded = string(raw)
	}

	decoded = strings.ReplaceAll(decoded, "\r\n", "\n")
	decoded = strings.ReplaceAll(decoded, "\r", "\n")
	return decoded, nil
}

func writeTXT(text string, out io.Writer) error {
	_, err := io.WriteString(out, text)
	return err
}
