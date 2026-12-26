package ingest

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

type DocxExtractor struct {
}

func (ex *DocxExtractor) Extract(data []byte) ([]page, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open docx zip: %w", err)
	}

	var docFile *zip.File
	for _, f := range r.File {
		if f.Name == "word/document.xml" {
			docFile = f
			break
		}
	}
	if docFile == nil {
		return nil, fmt.Errorf("word/document.xml not found in docx")
	}

	rc, err := docFile.Open()
	if err != nil {
		return nil, fmt.Errorf("open word/document.xml: %w", err)
	}
	defer rc.Close()

	decoder := xml.NewDecoder(rc)
	var (
		pages   []page
		b       strings.Builder
		inText  bool
		pageNum = 1
	)

	flushPage := func() {
		if text := strings.TrimSpace(b.String()); text != "" {
			pages = append(pages, page{
				number: pageNum,
				text:   text,
			})
			pageNum++
		}
		b.Reset()
	}

	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse docx xml: %w", err)
		}

		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "t":
				inText = true
			case "tab":
				b.WriteByte('\t')
			case "br":
				if isPageBreak(t.Attr) {
					flushPage()
				} else {
					b.WriteByte('\n')
				}
			case "lastRenderedPageBreak":
				flushPage()
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inText = false
			case "p":
				b.WriteByte('\n')
			}
		case xml.CharData:
			if inText {
				b.Write(t)
			}
		}
	}

	flushPage()

	if len(pages) == 0 {
		return nil, nil
	}
	return pages, nil
}

func isPageBreak(attrs []xml.Attr) bool {
	for _, a := range attrs {
		if a.Name.Local == "type" && a.Value == "page" {
			return true
		}
	}
	return false
}
