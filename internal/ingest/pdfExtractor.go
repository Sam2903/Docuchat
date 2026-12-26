package ingest

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/ledongthuc/pdf"
)

type PDFExtractor struct {
}

func (ex *PDFExtractor) Extract(data []byte) (pages []page, err error) {
	// The PDF library can panic on malformed files; turn that into an error.
	defer func() {
		if r := recover(); r != nil {
			pages, err = nil, fmt.Errorf("could not parse PDF: %v", r)
		}
	}()

	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	n := r.NumPage()
	if n > MaxPages {
		return nil, ErrTooManyPages
	}
	for i := 1; i <= n; i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		text, perr := p.GetPlainText(nil)
		if perr != nil || strings.TrimSpace(text) == "" {
			continue
		}
		pages = append(pages, page{number: i, text: text})
	}
	return pages, nil
}
