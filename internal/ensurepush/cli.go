package ensurepush

import (
	"fmt"
	"os"
	"runtime"

	"github.com/spf13/cobra"
)

// version will be overridden at build time via -ldflags.
var version = "dev"

// flag options
type cliFlags struct {
	filter        []string
	all           bool
	maxDepth      int
	jobs          int
	output        string
	fetch         bool
	includeHidden bool
	exclude       []string
	quiet         bool
	verbose       bool
	noColor       bool
}

// possible exit codes
const (
	exitNoMatch = 0
	exitMatched = 1
	exitUsage   = 2
	exitFatal   = 3
)

func newRootCmd() *cobra.Command {
	f := &cliFlags{}

	cmd := &cobra.Command{
		Use:   "ensure-push [flags] [paths...]",
		Short: "Find git repositories that are unpushed or have no remote",
		Long: "ensure-push scans PATHS (default: the current directory) recursively for\n" +
			"git repositories and reports the ones that need attention: repositories\n" +
			"with no remote, or with local commits not pushed to their remote.",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd, f, args)
		},
	}

	fl := cmd.Flags()
	fl.StringSliceVarP(&f.filter, "filter", "f", []string{string(CatAttention)},
		"categories to show: no-remote, no-upstream, unpushed, behind, diverged, dirty, clean, attention, all")
	fl.BoolVarP(&f.all, "all", "a", false, "show every repository (alias for --filter all)")
	fl.IntVarP(&f.maxDepth, "max-depth", "d", -1, "max directory depth to descend; -1 = unlimited")
	fl.IntVarP(&f.jobs, "jobs", "j", runtime.NumCPU(), "repositories inspected concurrently")
	fl.StringVarP(&f.output, "output", "o", string(FormatTable), "output format: table, json, paths")
	fl.BoolVar(&f.fetch, "fetch", false, "fetch remotes before computing status (network access)")
	fl.BoolVar(&f.includeHidden, "include-hidden", false, "descend into hidden directories")
	fl.StringSliceVar(&f.exclude, "exclude", nil, "glob patterns of paths to skip (repeatable)")
	fl.BoolVarP(&f.quiet, "quiet", "q", false, "print only matching repo paths (same as -o paths)")
	fl.BoolVarP(&f.verbose, "verbose", "v", false, "show per-branch ahead/behind detail")
	fl.BoolVar(&f.noColor, "no-color", false, "disable colored output")

	return cmd
}

func run(cmd *cobra.Command, f *cliFlags, args []string) error {
	// Resolve filter selection.
	filterValues := f.filter
	if f.all {
		filterValues = []string{string(CatAll)}
	}
	selected, err := ParseFilter(filterValues)
	if err != nil {
		return usageError(err)
	}

	// Resolve output format.
	outFormat := Format(f.output)
	if f.quiet {
		outFormat = FormatPaths
	}
	switch outFormat {
	case FormatTable, FormatJSON, FormatPaths:
	default:
		return usageError(fmt.Errorf("unknown output format %q", f.output))
	}

	roots := args
	if len(roots) == 0 {
		roots = []string{"."}
	}

	statuses, err := Scan(ScanOptions{
		Roots:         roots,
		MaxDepth:      f.maxDepth,
		Jobs:          f.jobs,
		Exclude:       f.exclude,
		IncludeHidden: f.includeHidden,
		Fetch:         f.fetch,
	})
	if err != nil {
		return err
	}

	matched := statuses[:0]
	for _, s := range statuses {
		// Always surface repos that couldn't be inspected.
		if s.Err != nil || selected.Matches(s.Categories()) {
			matched = append(matched, s)
		}
	}

	if err := Render(cmd.OutOrStdout(), matched, ReportOptions{
		Format:  outFormat,
		Verbose: f.verbose,
		Color:   !f.noColor,
	}); err != nil {
		return err
	}

	if len(matched) > 0 {
		// Signal "found something" via exit code without printing an error.
		return &exitCodeError{code: exitMatched}
	}
	return nil
}

// runs the root command and exits the process with the proper code.
func Execute() {
	cmd := newRootCmd()
	err := cmd.Execute()
	if err == nil {
		os.Exit(exitNoMatch)
	}

	if ec, ok := err.(*exitCodeError); ok {
		os.Exit(ec.code)
	}
	if ue, ok := err.(*usageErr); ok {
		fmt.Fprintln(os.Stderr, "error:", ue.err)
		os.Exit(exitUsage)
	}

	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(exitFatal)
}

// carries a desired process exit code without an error message.
type exitCodeError struct{ code int }

func (e *exitCodeError) Error() string { return fmt.Sprintf("exit code %d", e.code) }

// marks an error as a usage problem (exit code 2).
type usageErr struct{ err error }

func (e *usageErr) Error() string { return e.err.Error() }

func usageError(err error) error { return &usageErr{err: err} }
