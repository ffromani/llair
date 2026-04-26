// SPDX-License-Identifier: Apache-2.0

package version

var (
	version   = "dev"
	gitcommit = "unknown"
)

func Version() string {
	return version
}

func GitCommit() string {
	return gitcommit
}
