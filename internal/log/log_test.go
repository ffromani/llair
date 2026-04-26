// SPDX-License-Identifier: Apache-2.0

package log

import (
	"bytes"
	"strings"
	"testing"
)

func TestDefaultNonNil(t *testing.T) {
	lh := Default()
	if lh == nil {
		t.Fatalf("nil default")
	}
}

func TestSetDefaultBuffer(t *testing.T) {
	buf := new(bytes.Buffer)
	SetDefault(Background(buf))

	msg := "foo=42"
	lh := Default()
	lh.Printf(msg)

	got := buf.String()
	if !strings.Contains(got, msg) {
		t.Fatalf("failed to reroute default logger: got=%q expected=%q", got, msg)
	}
}
