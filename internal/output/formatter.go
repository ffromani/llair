// SPDX-License-Identifier: Apache-2.0

package output

import "fmt"

const (
	FormatTable string = "table"
)

type ErrUnsupportedFormat struct {
	Name string
}

func (err ErrUnsupportedFormat) Error() string {
	return fmt.Sprintf("unsupported format %q (supported: %v)", err.Name, SupportedFormats())
}

// Row is a slice of string values, one per column.
type Row []string

// Formatter renders structured data to its bound writer.
// The writer is baked in at construction time via FormatFor.
type Formatter interface {
	Render(headers []string, rows []Row)
	Writer() *Writer
}

// SupportedFormats lists the format names accepted by FormatFor.
func SupportedFormats() []string {
	return []string{
		FormatTable,
	}
}

// FormatFor returns the Formatter for the given format name, bound to w.
// Color is derived from w's TTY state.
func FormatFor(name string, w *Writer) (Formatter, error) {
	switch name {
	case FormatTable:
		return NewTable(w), nil
	default:
		return nil, ErrUnsupportedFormat{Name: name}
	}
}
