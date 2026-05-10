// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ffromani/llair/internal/config"
	"github.com/ffromani/llair/internal/output"
	"github.com/ffromani/llair/internal/store"
)

const (
	dfAll     = "@all"
	dfModels  = "models"
	dfPartial = "partial"
	dfOrphans = "orphans"
	dfCache   = "cache"
)

// dfTargets is the list of allowed targets, with the convention: default first
type dfTargets []string

func (dt dfTargets) String() string {
	if len(dt) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(dt[0] + " (default)")
	for _, what := range dt[1:] {
		sb.WriteString(", " + what)
	}
	return sb.String()
}

func getDfTargets() dfTargets {
	return []string{
		dfModels, dfPartial, dfOrphans, dfCache, dfAll,
	}
}

type dfOptions struct {
	Format string
	Path   string
}

func NewDFCommand(opts *Options) *cobra.Command {
	dfOpts := dfOptions{
		Format: "table",
	}

	dfCmd := &cobra.Command{
		Use:   "df",
		Short: "Show disk usage of the data store",
		Example: `  llair df
  llair df [what1|what2[...]whatN]
  llair df -v
  llair df --path ggml-org

  what: ` + getDfTargets().String(),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDf(cmd, opts, &dfOpts, args)
		},
	}

	dfCmd.Flags().StringVar(&dfOpts.Format, "format", dfOpts.Format, "Output format")
	dfCmd.Flags().StringVar(&dfOpts.Path, "path", dfOpts.Path, "Restrict to an [org[/repo]] subtree")

	return dfCmd
}

func runDf(cmd *cobra.Command, opts *Options, dfOpts *dfOptions, args []string) error {
	stdout := output.NewWriter(cmd.OutOrStdout())
	formatter, err := output.FormatFor(dfOpts.Format, stdout)
	if err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	st := store.New(cfg.Storage.Path)
	usage, err := st.Usage(store.UsageOptions{
		Filter: dfOpts.Path,
	})
	if err != nil {
		return err
	}

	targets := getDfTargets()
	what := []string{}
	for _, arg := range args {
		item := strings.ToLower(arg)
		if !slices.Contains(targets, item) {
			continue
		}
		what = append(what, item)
	}
	if len(what) == 0 {
		what = append(what, dfModels) // default
	}
	wantAll := slices.Contains(what, dfAll)

	rendered := 0
	for _, tgt := range []struct {
		what     string
		override bool
		render   func(int, int, output.Formatter, store.Usage) bool
	}{
		{dfModels, wantAll, renderDfModels},
		{dfPartial, wantAll, renderDfPartial},
		{dfOrphans, wantAll, renderDfOrphans},
		{dfCache, wantAll, renderDfCache},
		{"", true, renderDfFooter}, // depends only on verbosity
	} {
		if tgt.override || slices.Contains(what, tgt.what) {
			wrote := tgt.render(rendered, opts.Verbose, formatter, usage)
			if wrote {
				rendered++
			}
		}
	}
	return nil
}

func renderDfModels(rendered, verbose int, formatter output.Formatter, u store.Usage) bool {
	if u.Models.Count == 0 {
		return false
	}
	w := formatter.Writer() // shortcut
	if rendered > 0 {
		fmt.Fprintf(w, "\n")
	}
	if verbose >= 2 {
		fmt.Fprintf(w, "%s: %s\n", w.Bold("MODELS"), output.FormatSize(u.Models.Size))
	}
	formatter.Render(
		[]string{"REPOSITORY", "FILE", "SIZE"},
		dfModelRows(u.Models.Entries, u.StorePath),
	)
	return true
}

func renderDfPartial(rendered, verbose int, formatter output.Formatter, u store.Usage) bool {
	if u.Partial.Count == 0 {
		return false
	}
	w := formatter.Writer() // shortcut
	if rendered > 0 {
		fmt.Fprintf(w, "\n")
	}
	if verbose >= 2 {
		fmt.Fprintf(w, "%s: %s\n", w.Bold("PARTIAL DOWNLOADS"), output.FormatSize(u.Partial.Size))
	}
	formatter.Render(
		[]string{"REPOSITORY", "FILE", "SIZE", "STATE"},
		dfPartialRows(u.Partial.Entries, u.StorePath),
	)
	return true
}

func renderDfOrphans(rendered, verbose int, formatter output.Formatter, u store.Usage) bool {
	if u.Orphans.Count == 0 {
		return false
	}
	w := formatter.Writer() // shortcut
	if rendered > 0 {
		fmt.Fprintf(w, "\n")
	}
	if verbose >= 2 {
		fmt.Fprintf(w, "%s: %s\n", w.Bold("ORPHANS"), output.FormatSize(u.Orphans.Size))
	}
	formatter.Render(
		[]string{"PATH", "SIZE"},
		dfOrphanRows(u.Orphans.Entries, u.StorePath),
	)
	return true
}

func renderDfCache(rendered, verbose int, formatter output.Formatter, u store.Usage) bool {
	if u.APICache.Size == 0 {
		return false
	}
	w := formatter.Writer() // shortcut
	if rendered > 0 {
		fmt.Fprintf(w, "\n")
	}
	fmt.Fprintf(w, "%s: %s\n", w.Bold("API CACHE"), output.FormatSize(u.APICache.Size))
	return true
}

func dfModelRows(entries []store.Entry, modelsDir string) []output.Row {
	sortEntries(entries)
	rows := make([]output.Row, 0, len(entries))
	for _, e := range entries {
		org, repo, file := splitStorePath(e.Path, modelsDir)
		rows = append(rows, output.Row{org + "/" + repo, file, output.FormatSize(e.Size)})
	}
	return rows
}

func dfPartialRows(entries []store.Entry, modelsDir string) []output.Row {
	sortEntries(entries)
	rows := make([]output.Row, 0, len(entries))
	for _, e := range entries {
		org, repo, file := splitStorePath(e.Path, modelsDir)
		rows = append(rows, output.Row{org + "/" + repo, file, output.FormatSize(e.Size), e.Detail})
	}
	return rows
}

func dfOrphanRows(entries []store.Entry, modelsDir string) []output.Row {
	sortEntries(entries)
	rows := make([]output.Row, 0, len(entries))
	for _, e := range entries {
		rel, err := filepath.Rel(modelsDir, e.Path)
		if err != nil {
			rel = e.Path
		}
		rows = append(rows, output.Row{rel, output.FormatSize(e.Size)})
	}
	return rows
}

func sortEntries(entries []store.Entry) {
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
}

func splitStorePath(path, modelsDir string) (org, repo, file string) {
	rel, err := filepath.Rel(modelsDir, path)
	if err != nil {
		return "", "", filepath.Base(path)
	}
	parts := strings.SplitN(rel, string(filepath.Separator), 3)
	if len(parts) < 3 {
		return "", "", rel
	}
	return parts[0], parts[1], parts[2]
}

func renderDfFooter(rendered, verbose int, formatter output.Formatter, u store.Usage) bool {
	w := formatter.Writer()
	if verbose < 2 {
		return false
	}
	status := " (empty)"
	if totSize := u.TotalSize(); totSize > 0 {
		modelCount := strconv.Itoa(u.Models.Count)
		modelTag := " model"
		if u.Models.Count > 1 {
			modelTag = " models"
		}
		status = " (" + output.FormatSize(totSize) + " | " + modelCount + modelTag + ")"
	}
	if rendered > 0 {
		fmt.Println("")
	}
	fmt.Fprintf(w, "Store: %s%s\n", u.StorePath, status)
	if u.FSTotal <= 0 {
		return true
	}
	used := u.FSTotal - u.FSFree
	pct := int(float64(used) / float64(u.FSTotal) * 100)
	fmt.Fprintf(w, "Filesystem:   %s free of %s  (%d%% used)\n",
		output.FormatSize(u.FSFree), output.FormatSize(u.FSTotal), pct)
	return true
}
