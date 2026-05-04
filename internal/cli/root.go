// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"github.com/spf13/cobra"

	llog "github.com/ffromani/llair/internal/log"
)

type Options struct {
	Debug bool
}

func NewRootCommand() *cobra.Command {
	opts := Options{}

	rootCmd := &cobra.Command{
		Use:   "llair",
		Short: "Manage GGUF models for llama.cpp",
		Long:  "llair is a CLI tool for managing GGUF model files with a docker/podman-inspired UX.",
		Example: `  llair search --org TheBloke
  llair pull gemma-3-1b-it-GGUF:Q4_K_M
  llair ls
  llair path gemma-3-1b-it-GGUF:Q4_K_M
  llair rm gemma-3-1b-it-GGUF:Q4_K_M --force`,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			if opts.Debug {
				llog.SetDefault(llog.Background(cmd.ErrOrStderr()))
			}
			return nil
		},
	}

	rootCmd.PersistentFlags().BoolVar(&opts.Debug, "debug", false,
		"Enable verbose debug logging")

	rootCmd.AddCommand(NewPathCommand())
	rootCmd.AddCommand(NewVersionCommand())

	return rootCmd
}
