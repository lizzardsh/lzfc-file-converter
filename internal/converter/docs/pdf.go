package docs

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lizzardsh/lzfc-file-converter/internal/converter"
	"github.com/dslipak/pdf"
	"github.com/go-pdf/fpdf"
)

func init() {
	converter.Register("pdf", "txt", func(src *os.File, size int64, out io.Writer) error {
		text, err := readPDF(src, size)
		if err != nil {
			return err
		}
		return writeTXT(text, out)
	})
	converter.Register("pdf", "docx", func(src *os.File, size int64, out io.Writer) error {
		text, err := readPDF(src, size)
		if err != nil {
			return err
		}
		return writeDOCX(text, out)
	})
}

// readPDF extracts plain text page-by-page using row layout when available.
// shortcut: pure-Go text extraction via dslipak/pdf; scanned/image-only PDFs (no OCR) or exotic font encodings may yield empty or partial text.
func readPDF(r io.ReaderAt, size int64) (string, error) {
	reader, err := pdf.NewReader(r, size)
	if err != nil {
		return "", fmt.Errorf("open PDF: %w", err)
	}

	pages := reader.NumPage()
	if pages == 0 {
		return "", nil
	}

	var out strings.Builder
	for i := 1; i <= pages; i++ {
		if i > 1 {
			out.WriteString("\n\n")
		}
		page := reader.Page(i)
		if page.V.IsNull() {
			continue
		}
		rows, err := page.GetTextByRow()
		if err == nil && len(rows) > 0 {
			for rIdx, row := range rows {
				if rIdx > 0 {
					out.WriteByte('\n')
				}
				var lastX float64
				var lastLen int
				for tIdx, frag := range row.Content {
					if tIdx > 0 && lastLen > 0 && frag.S != "" {
						prevEndsSpace := strings.HasSuffix(row.Content[tIdx-1].S, " ")
						currStartsSpace := strings.HasPrefix(frag.S, " ")
						// Approximate horizontal gap beyond kerning to restore word boundaries.
						if !prevEndsSpace && !currStartsSpace && frag.X-lastX > float64(lastLen)*2.5+2.0 {
							out.WriteByte(' ')
						}
					}
					out.WriteString(frag.S)
					lastX = frag.X
					lastLen = len(frag.S)
				}
			}
			continue
		}

		plain, err := page.GetPlainText(nil)
		if err != nil {
			return "", fmt.Errorf("extract text from PDF page %d: %w", i, err)
		}
		out.WriteString(plain)
	}

	return strings.TrimRight(out.String(), "\n"), nil
}

func writePDF(text string, out io.Writer) error {
	doc := fpdf.New("P", "mm", "A4", "")
	doc.SetMargins(15, 15, 15)
	doc.SetAutoPageBreak(true, 15)
	doc.AddPage()

	translate := loadBestFont(doc)

	const lineHeight = 5.5
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		if line == "" {
			doc.Ln(lineHeight)
			continue
		}
		if translate != nil {
			line = translate(line)
		}
		doc.MultiCell(0, lineHeight, line, "", "L", false)
	}

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return fmt.Errorf("render PDF: %w", err)
	}
	if doc.Error() != nil {
		return fmt.Errorf("build PDF: %w", doc.Error())
	}
	_, err := out.Write(buf.Bytes())
	return err
}

func loadBestFont(doc *fpdf.Fpdf) func(string) string {
	candidates := []string{
		`C:\Windows\Fonts\segoeui.ttf`,
		`C:\Windows\Fonts\arial.ttf`,
		`/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf`,
		`/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf`,
	}
	for _, p := range candidates {
		fontBytes, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		doc.AddUTF8FontFromBytes("lzfc-sans", "", fontBytes)
		if doc.Ok() {
			doc.SetFont("lzfc-sans", "", 11)
			return nil
		}
	}
	doc.SetFont("Helvetica", "", 11)
	return doc.UnicodeTranslatorFromDescriptor("")
}
