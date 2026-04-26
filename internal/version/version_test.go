// SPDX-License-Identifier: Apache-2.0

package version

import "testing"

func TestDefaultNonEmpty(t *testing.T) {
	if Version() == "" {
		t.Errorf("empty default version")
	}
	if GitCommit() == "" {
		t.Errorf("empty default gitcommit")
	}
}
