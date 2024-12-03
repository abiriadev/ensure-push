package ensurepush

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// an output rendering style.
type Format string

const (
	FormatTable Format = "table" // aligned table
	FormatJSON  Format = "json"  // JSON array
	FormatPaths Format = "paths" // one repo path per line
)

// control rendering.
type ReportOptions struct {
	Format  Format
	Verbose bool // show per-branch ahead/behind detail (table format)
	Color   bool
}

// writes the given statuses to w in the configured format.
func Render(w io.Writer, statuses []Status, opts ReportOptions) error {
	switch opts.Format {
	case FormatPaths:
		return renderPaths(w, statuses)
	case FormatJSON:
		return renderJSON(w, statuses)
	default:
		return renderTable(w, statuses, opts)
	}
}

func renderPaths(w io.Writer, statuses []Status) error {
	for _, s := range statuses {
		if _, err := fmt.Fprintln(w, s.Path); err != nil {
			return err
		}
	}
	return nil
}

// the JSON projection of a Status (errors and derived categories made explicit).
// marshal
type jsonStatus struct {
	Path       string         `json:"path"`
	Remotes    []string       `json:"remotes"`
	Branches   []BranchStatus `json:"branches"`
	Dirty      bool           `json:"dirty"`
	Categories []Category     `json:"categories"`
	Error      string         `json:"error,omitempty"`
}

func renderJSON(w io.Writer, statuses []Status) error {
	out := make([]jsonStatus, 0, len(statuses))
	for _, s := range statuses {
		js := jsonStatus{
			Path:       s.Path,
			Remotes:    s.Remotes,
			Branches:   s.Branches,
			Dirty:      s.Dirty,
			Categories: s.Categories(),
		}
		if s.Err != nil {
			js.Error = s.Err.Error()
		}
		out = append(out, js)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func renderTable(w io.Writer, statuses []Status, opts ReportOptions) error {
	if len(statuses) == 0 {
		_, err := fmt.Fprintln(w, "no matching repositories")
		return err
	}
	color := opts.Color && colorAllowed(w)

	// Column width is computed from the uncolored labels so that ANSI escape
	// bytes never count toward alignment.
	width := len("STATUS")
	plain := make([]string, len(statuses))
	for i, s := range statuses {
		plain[i] = statusLabel(s, false)
		if len(plain[i]) > width {
			width = len(plain[i])
		}
	}

	fmt.Fprintf(w, "%-*s  %s\n", width, "STATUS", "PATH")
	for i, s := range statuses {
		label := statusLabel(s, color)
		pad := strings.Repeat(" ", width-len(plain[i]))
		fmt.Fprintf(w, "%s%s  %s\n", label, pad, s.Path)
		if opts.Verbose {
			for _, b := range s.Branches {
				fmt.Fprintf(w, "    %s\n", branchLabel(b))
			}
		}
	}
	return nil
}

// statusLabel renders a repo's categories as a comma-separated, optionally colored label.
func statusLabel(s Status, color bool) string {
	if s.Err != nil {
		return colorize("error", colorRed, color)
	}
	cats := s.Categories()
	parts := make([]string, len(cats))
	for i, c := range cats {
		parts[i] = colorize(string(c), categoryColor(c), color)
	}
	return strings.Join(parts, ",")
}

func branchLabel(b BranchStatus) string {
	switch {
	case b.Upstream == "":
		return fmt.Sprintf("%s -> (no upstream)", b.Name)
	default:
		return fmt.Sprintf("%s -> %s [ahead %d, behind %d]", b.Name, b.Upstream, b.Ahead, b.Behind)
	}
}

// ANSI color codes.
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorGreen  = "\033[32m"
)

func categoryColor(c Category) string {
	switch c {
	case CatNoRemote, CatDiverged:
		return colorRed
	case CatUnpushed, CatNoUpstream, CatBehind, CatDirty:
		return colorYellow
	case CatClean:
		return colorGreen
	default:
		return ""
	}
}

func colorize(s, code string, enabled bool) string {
	if !enabled || code == "" {
		return s
	}
	return code + s + colorReset
}

// colorAllowed reports whether ANSI color should be emitted to w: only when w
// is a terminal and NO_COLOR is unset.
func colorAllowed(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}
