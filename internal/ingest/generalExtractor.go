package ingest

import (
	"unicode/utf8"
)

type GeneralExtractor struct {
}

func (ex *GeneralExtractor) Extract(data []byte) ([]page, error) {
	if !utf8.Valid(data) {
		return nil, ErrUnsupportedType
	}
	return []page{{number: 1, text: string(data)}}, nil // plain text counts as one page
}
