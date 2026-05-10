// SPDX-License-Identifier: Apache-2.0

package output

import "testing"

func TestFormatSize(t *testing.T) {
	tests := []struct {
		bytes int64
		want  string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1048576, "1 MB"},
		{1073741824, "1.0 GB"},
		{5368709120, "5.0 GB"},
		{1572864, "2 MB"},
		{2621440000, "2.4 GB"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := FormatSize(tt.bytes)
			if got != tt.want {
				t.Errorf("FormatSize(%d) = %q, want %q", tt.bytes, got, tt.want)
			}
		})
	}
}
