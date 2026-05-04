// SPDX-License-Identifier: Apache-2.0

package huggingface

import "strings"

// ParseReference parses a model reference like [org/]repo[:file_hint].
func ParseReference(ref, defaultOrg string) (org, repo, fileHint string) {
	org = defaultOrg

	parts := strings.SplitN(ref, ":", 2)
	repoStr := parts[0]
	if len(parts) == 2 {
		fileHint = parts[1]
	}

	slashParts := strings.SplitN(repoStr, "/", 2)
	if len(slashParts) == 2 {
		org = slashParts[0]
		repo = slashParts[1]
	} else {
		repo = slashParts[0]
	}

	return org, repo, fileHint
}
