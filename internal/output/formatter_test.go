// SPDX-License-Identifier: Apache-2.0

package output

import (
	"bytes"
	"errors"
	"testing"
)

func TestFormatForTable(t *testing.T) {
	f, err := FormatFor(FormatTable, NewWriter(new(bytes.Buffer)))
	if err != nil {
		t.Fatalf("FormatFor(table) error: %v", err)
	}
	if _, ok := f.(Table); !ok {
		t.Errorf("FormatFor(table) returned %T, want Table", f)
	}
}

func TestFormatForUnsupported(t *testing.T) {
	_, err := FormatFor("json", NewWriter(new(bytes.Buffer)))
	if err == nil {
		t.Fatal("FormatFor(json) should error in MVP")
	}
	if !errors.Is(err, ErrUnsupportedFormat{Name: "json"}) {
		t.Errorf("error = %v, want 'unsupported format'", err)
	}
}

func TestFormatForEmpty(t *testing.T) {
	_, err := FormatFor("", NewWriter(new(bytes.Buffer)))
	if err == nil {
		t.Fatal("FormatFor('') should error")
	}
}

func TestSupportedFormats(t *testing.T) {
	fmts := SupportedFormats()
	if len(fmts) == 0 {
		t.Fatal("SupportedFormats should not be empty")
	}
	for _, name := range fmts {
		if _, err := FormatFor(name, NewWriter(new(bytes.Buffer))); err != nil {
			t.Errorf("FormatFor(%q) listed in SupportedFormats but errors: %v", name, err)
		}
	}
}
