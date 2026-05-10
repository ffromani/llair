// SPDX-License-Identifier: Apache-2.0

package output

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestTableRender(t *testing.T) {
	var buf bytes.Buffer
	NewTable(NewWriter(&buf)).Render([]string{"NAME", "SIZE", "STATUS"}, []Row{
		{"model-a", "1.2 GB", "ready"},
		{"model-b", "500 MB", "ready"},
	})
	out := buf.String()

	for _, want := range []string{"NAME", "SIZE", "model-a", "model-b"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 {
		t.Errorf("got %d lines, want 3", len(lines))
	}
}

func TestTableRenderEmpty(t *testing.T) {
	var buf bytes.Buffer
	NewTable(NewWriter(&buf)).Render([]string{"NAME", "SIZE"}, nil)
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 1 {
		t.Errorf("got %d lines, want 1 (header only)", len(lines))
	}
}

func TestTableAlignment(t *testing.T) {
	var buf bytes.Buffer
	NewTable(NewWriter(&buf)).Render([]string{"SHORT", "LONG HEADER"}, []Row{
		{"a", "value1"},
		{"longer text", "v2"},
	})
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3", len(lines))
	}
	if !strings.Contains(buf.String(), "longer text") {
		t.Error("missing longer text")
	}
}

func TestTableColumnAlignment(t *testing.T) {
	var buf bytes.Buffer
	// Force color on for a non-TTY buffer to test ANSI alignment.
	w := &Writer{w: &buf, pal: Palette{Enabled: true}}
	NewTable(w).Render([]string{"REPOSITORY", "SIZE", "STATUS"}, []Row{
		{"ggml-org/gemma", "1.2 GB", "ready"},
	})
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2", len(lines))
	}

	stripped := stripANSI(lines[0])
	hdrPos := strings.Index(stripped, "SIZE")
	dataPos := strings.Index(lines[1], "1.2 GB")
	if hdrPos < 0 || dataPos < 0 {
		t.Fatalf("could not find columns: header=%d data=%d", hdrPos, dataPos)
	}
	if hdrPos != dataPos {
		t.Errorf("column misalignment: 'SIZE' at %d, '1.2 GB' at %d\nheader: %q\ndata:   %q",
			hdrPos, dataPos, stripped, lines[1])
	}
}

func stripANSI(s string) string {
	var out strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '\033' && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && s[j] != 'm' {
				j++
			}
			i = j + 1
		} else {
			out.WriteByte(s[i])
			i++
		}
	}
	return out.String()
}

func TestWriterImplementsIOWriter(t *testing.T) {
	var _ interface{ Write([]byte) (int, error) } = NewWriter(new(bytes.Buffer))
	// compile-time check only
}

func TestWriterNoColor(t *testing.T) {
	var buf bytes.Buffer
	w := NewWriter(&buf)
	if w.Yellow("x") != "x" {
		t.Error("Yellow should be passthrough for non-TTY writer")
	}
	if w.Bold("x") != "x" {
		t.Error("Bold should be passthrough for non-TTY writer")
	}
}

func TestWriterWrite(t *testing.T) {
	var buf bytes.Buffer
	w := NewWriter(&buf)
	fmt.Fprint(w, "hello")
	if buf.String() != "hello" {
		t.Errorf("Write routed to wrong target: got %q", buf.String())
	}
}

func TestBoldNoColor(t *testing.T) {
	got := Palette{}.Bold("hello")
	if got != "hello" {
		t.Errorf("Bold() with color disabled = %q, want 'hello'", got)
	}
}

func TestBoldWithColor(t *testing.T) {
	got := Palette{Enabled: true}.Bold("hello")
	if !strings.Contains(got, "hello") {
		t.Error("Bold() should contain the original string")
	}
	if !strings.Contains(got, ansiBold) {
		t.Error("Bold() should contain ANSI bold code")
	}
	if !strings.Contains(got, ansiReset) {
		t.Error("Bold() should contain ANSI reset code")
	}
}

func TestDim(t *testing.T) {
	if !strings.Contains(Palette{Enabled: true}.Dim("text"), ansiDim) {
		t.Error("Dim() should contain ANSI dim code")
	}
}

func TestRed(t *testing.T) {
	if !strings.Contains(Palette{Enabled: true}.Red("error"), ansiRed) {
		t.Error("Red() should contain ANSI red code")
	}
}

func TestYellow(t *testing.T) {
	if !strings.Contains(Palette{Enabled: true}.Yellow("warning"), ansiYellow) {
		t.Error("Yellow() should contain ANSI yellow code")
	}
}

func TestColorsDisabled(t *testing.T) {
	p := Palette{}
	if p.Dim("x") != "x" {
		t.Error("Dim should be passthrough when disabled")
	}
	if p.Red("x") != "x" {
		t.Error("Red should be passthrough when disabled")
	}
	if p.Yellow("x") != "x" {
		t.Error("Yellow should be passthrough when disabled")
	}
}
