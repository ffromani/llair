// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ffromani/llair/internal/config"
	"github.com/ffromani/llair/internal/huggingface"
	"github.com/ffromani/llair/internal/store"
)

// magicPathStore is the special argument that prints the base models directory.
const magicPathStore = "@store"

func NewPathCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "path <reference>",
		Short: "Print the local file path for a downloaded model",
		Long: `Prints the absolute path to a locally downloaded GGUF file.
Designed for shell composition: llama-cli -m $(llair path model:quant)

Use the special argument @store to print the base models directory.`,
		Example: `  llair path gemma-3-1b-it-GGUF:Q4_K_M
  llama-cli -m $(llair path gemma-3-1b-it-GGUF:Q4_K_M)
  llair path @store`,
		Args: cobra.ExactArgs(1),
		RunE: runPath,
	}
}

func runPath(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	st := store.New(cfg.Storage.Path)

	if args[0] == magicPathStore {
		fmt.Fprintln(cmd.OutOrStdout(), st.ModelsDir())
		return nil
	}

	org, repo, fileHint := huggingface.ParseReference(args[0], cfg.HuggingFace.Organization)

	m, err := st.Resolve(org, repo, fileHint)
	if err != nil {
		return err
	}

	// stdout only — clean path for piping
	fmt.Fprintln(cmd.OutOrStdout(), m.Path)
	return nil
}
