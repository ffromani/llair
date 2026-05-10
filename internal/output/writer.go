// SPDX-License-Identifier: Apache-2.0

package output

import "io"

// Writer bundles an io.Writer with a Palette so the styling methods and the
// write target are always the same underlying stream. Construct with
// NewWriter, then pass wherever io.Writer is accepted.
type Writer struct {
	w   io.Writer
	pal Palette
}

// NewWriter wraps w, enabling color when w is a TTY.
func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w, pal: NewPalette(w)}
}

// Write implements io.Writer.
func (sw *Writer) Write(p []byte) (int, error) { return sw.w.Write(p) }

func (sw *Writer) Bold(s string) string   { return sw.pal.Bold(s) }
func (sw *Writer) Dim(s string) string    { return sw.pal.Dim(s) }
func (sw *Writer) Red(s string) string    { return sw.pal.Red(s) }
func (sw *Writer) Yellow(s string) string { return sw.pal.Yellow(s) }
