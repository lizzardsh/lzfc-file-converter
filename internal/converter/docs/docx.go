package docs

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lizzardsh/lzfc-file-converter/internal/converter"
)

func init() {
	converter.Register("docx", "txt", func(src *os.File, size int64, out io.Writer) error {
		text, err := readDOCX(src, size)
		if err != nil {
			return err
		}
		return writeTXT(text, out)
	})
	converter.Register("docx", "pdf", func(src *os.File, size int64, out io.Writer) error {
		text, err := readDOCX(src, size)
		if err != nil {
			return err
		}
		return writePDF(text, out)
	})
}

func readDOCX(r io.ReaderAt, size int64) (string, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return "", fmt.Errorf("open DOCX archive: %w", err)
	}

	var docFile *zip.File
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			docFile = f
			break
		}
	}
	if docFile == nil {
		return "", errors.New("invalid DOCX: missing word/document.xml")
	}

	rc, err := docFile.Open()
	if err != nil {
		return "", fmt.Errorf("open word/document.xml: %w", err)
	}
	defer rc.Close()

	dec := xml.NewDecoder(rc)
	var b strings.Builder
	var inText bool
	var firstPara = true
	var needCellTab bool

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("parse word/document.xml: %w", err)
		}

		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "p":
				if !firstPara && !needCellTab {
					b.WriteByte('\n')
				}
				firstPara = false
				needCellTab = false
			case "t":
				inText = true
			case "tab":
				b.WriteByte('\t')
			case "br", "cr":
				b.WriteByte('\n')
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inText = false
			case "tc":
				needCellTab = true
			case "tr":
				needCellTab = false
			}
			if needCellTab && t.Name.Local == "tc" {
				b.WriteByte('\t')
			}
		case xml.CharData:
			if inText {
				b.Write(t)
			}
		}
	}

	return strings.TrimRight(b.String(), "\t"), nil
}

const docxContentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`

const docxRootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

func writeDOCX(text string, out io.Writer) error {
	zw := zip.NewWriter(out)

	files := []struct {
		name string
		data []byte
	}{
		{"[Content_Types].xml", []byte(docxContentTypes)},
		{"_rels/.rels", []byte(docxRootRels)},
		{"word/document.xml", buildDocumentXML(text)},
	}

	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			_ = zw.Close()
			return fmt.Errorf("create %s in DOCX: %w", f.name, err)
		}
		if _, err := w.Write(f.data); err != nil {
			_ = zw.Close()
			return fmt.Errorf("write %s in DOCX: %w", f.name, err)
		}
	}

	return zw.Close()
}

func buildDocumentXML(text string) []byte {
	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	buf.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)

	lines := strings.Split(text, "\n")
	for _, line := range lines {
		buf.WriteString(`<w:p>`)
		if line != "" {
			parts := strings.Split(line, "\t")
			for i, part := range parts {
				if i > 0 {
					buf.WriteString(`<w:r><w:tab/></w:r>`)
				}
				if part != "" {
					buf.WriteString(`<w:r><w:t xml:space="preserve">`)
					_ = xml.EscapeText(&buf, []byte(part))
					buf.WriteString(`</w:t></w:r>`)
				}
			}
		}
		buf.WriteString(`</w:p>`)
	}

	buf.WriteString(`<w:sectPr/></w:body></w:document>`)
	return buf.Bytes()
}
