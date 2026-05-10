// SPDX-License-Identifier: Apache-2.0

package output

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"golang.org/x/term"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiDim    = "\033[2m"
	ansiRed    = "\033[31m"
	ansiYellow = "\033[33m"
)

// IsTTY reports whether w is connected to a terminal.
func IsTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// Palette holds color-enabled state for ANSI text helpers.
// Zero value has color disabled.
type Palette struct{ Enabled bool }

// NewPalette returns a Palette with color enabled when w is a TTY.
func NewPalette(w io.Writer) Palette { return Palette{Enabled: IsTTY(w)} }

func (p Palette) Bold(s string) string {
	if !p.Enabled {
		return s
	}
	return ansiBold + s + ansiReset
}

func (p Palette) Dim(s string) string {
	if !p.Enabled {
		return s
	}
	return ansiDim + s + ansiReset
}

func (p Palette) Red(s string) string {
	if !p.Enabled {
		return s
	}
	return ansiRed + s + ansiReset
}

func (p Palette) Yellow(s string) string {
	if !p.Enabled {
		return s
	}
	return ansiYellow + s + ansiReset
}

// Table is the MVP formatter, bound to a Writer at construction.
type Table struct{ w *Writer }

// NewTable returns a Table bound to w.
func NewTable(w *Writer) Table { return Table{w: w} }

func (t Table) Writer() *Writer {
	return t.w
}

func (t Table) Render(headers []string, rows []Row) {
	// Render into a buffer with plain text so tabwriter computes
	// column widths without being confused by ANSI escape sequences.
	var buf strings.Builder
	tw := tabwriter.NewWriter(&buf, 0, 4, 3, ' ', 0)

	fmt.Fprintln(tw, strings.Join(headers, "\t"))
	for _, row := range rows {
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	tw.Flush()

	// Apply bold to the first (header) line, write everything to t.w.
	lines := strings.SplitAfter(buf.String(), "\n")
	for i, line := range lines {
		if i == 0 && line != "" {
			fmt.Fprint(t.w, t.w.Bold(strings.TrimRight(line, "\n"))+"\n")
		} else {
			fmt.Fprint(t.w, line)
		}
	}
}
