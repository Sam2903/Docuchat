package ingest

import (
	"bytes"
	dbModels "docuchat/internal/models/dbModels"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"unicode/utf8"

	uuid "github.com/google/uuid"

	"github.com/ledongthuc/pdf"
)

const (
	MaxUploadBytes = 10 << 20
	MaxPages       = 150
	chunkSize      = 2000 // characters, roughly 500 tokens
	chunkOverlap   = 300
)

var (
	ErrTooLarge        = errors.New("file too large")
	ErrUnsupportedType = errors.New("unsupported file type")
	ErrTooManyPages    = errors.New("too many pages")
	ErrNoText          = errors.New("no extractable text (scanned PDFs are not supported)")
)

type page struct {
	number int
	text   string
}

// ChunksFromUpload turns an uploaded file into chunks ready for InsertBatch.
func ChunksFromUpload(fh *multipart.FileHeader) (*dbModels.Documents, []*dbModels.Chunk, error) {
	f, err := fh.Open()
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, MaxUploadBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if len(data) > MaxUploadBytes {
		return nil, nil, ErrTooLarge
	}

	docId := uuid.New().String()
	document := &dbModels.Documents{
		ID:     docId,
		Name:   fh.Filename,
		Status: "processing",
	}

	pages, err := extractPages(fh.Filename, data)
	if err != nil {
		return nil, nil, err
	}
	chunks := buildChunks(pages, docId)
	if len(chunks) == 0 {
		return nil, nil, ErrNoText
	}
	return document, chunks, nil
}

func extractPages(filename string, data []byte) ([]page, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".PDF", ".pdf", ".docx":
		return extractPDF(data)
	case ".txt", ".md":
		if !utf8.Valid(data) {
			return nil, ErrUnsupportedType
		}
		return []page{{number: 1, text: string(data)}}, nil // plain text counts as one page
	default:
		return nil, ErrUnsupportedType
	}
}

func extractPDF(data []byte) (pages []page, err error) {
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

// buildChunks splits each page separately (so a chunk never crosses a page)
// and numbers chunks continuously across the whole document.
func buildChunks(pages []page, docId string) []*dbModels.Chunk {
	var out []*dbModels.Chunk
	idx := int32(0)
	for _, p := range pages {
		for _, piece := range splitText(p.text, chunkSize, chunkOverlap) {
			out = append(out, &dbModels.Chunk{
				DocumentID: docId,
				Page:       int32(p.number),
				ChunkIndex: idx,
				Content:    piece,
			})
			idx++
		}
	}
	return out
}

// splitText cuts text into windows of about `size` characters with `overlap`
// characters repeated between neighbours, preferring sentence then word boundaries.
func splitText(text string, size, overlap int) []string {
	r := []rune(strings.Join(strings.Fields(text), " "))
	if len(r) == 0 {
		return nil
	}
	if overlap >= size/2 {
		overlap = size / 4
	}

	var out []string
	for start := 0; start < len(r); {
		end := start + size
		if end >= len(r) {
			out = append(out, string(r[start:]))
			break
		}
		cut := end
		for i := end; i > start+size/2; i-- { // sentence end
			if r[i] == ' ' && (r[i-1] == '.' || r[i-1] == '?' || r[i-1] == '!') {
				cut = i
				break
			}
		}
		if cut == end {
			for i := end; i > start+size/2; i-- { // any word boundary
				if r[i] == ' ' {
					cut = i
					break
				}
			}
		}
		out = append(out, strings.TrimSpace(string(r[start:cut])))
		start = cut - overlap
	}
	return out
}
