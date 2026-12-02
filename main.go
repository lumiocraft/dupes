// Dupes: find duplicate files safely. Report only by default; never deletes.
package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lumiocraft/dupes/internal/dupes"
)

var version = "1.0.1"

type list []string

func (l *list) String() string     { return strings.Join(*l, ",") }
func (l *list) Set(s string) error { *l = append(*l, s); return nil }

func human(n int64) string {
	u := []string{"B", "KB", "MB", "GB", "TB"}
	f := float64(n)
	i := 0
	for f >= 1024 && i < len(u)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", f, u[i])
}

func main() {
	var (
		minSize = flag.Int64("min-size", 1, "ignore files smaller than this many bytes")
		hidden  = flag.Bool("skip-hidden", false, "skip dot files and folders")
		format  = flag.String("format", "text", "text, json or csv")
		moveTo  = flag.String("move-to", "", "move extra copies into this folder (the first file in each group stays). Without this flag nothing is changed")
		dry     = flag.Bool("dry-run", false, "with --move-to: show what would move and change nothing")
		ver     = flag.Bool("version", false, "print the version")
		excl    list
	)
	flag.Var(&excl, "exclude", "glob matched against file or folder names (repeatable), e.g. --exclude '*.tmp'")
	flag.Parse()
	if *ver {
		fmt.Println("Dupes", version)
		return
	}
	roots := flag.Args()
	if len(roots) == 0 {
		roots = []string{"."}
	}
	for _, r := range roots {
		if st, err := os.Stat(r); err != nil || !st.IsDir() {
			fmt.Fprintf(os.Stderr, "dupes: %s is not a folder that exists\n", r)
			os.Exit(2)
		}
	}
	groups, skipped, err := dupes.Scan(roots, dupes.Options{MinSize: *minSize, SkipHidden: *hidden, Exclude: excl, SkipDir: *moveTo})
	if err != nil {
		fmt.Fprintln(os.Stderr, "dupes:", err)
		os.Exit(1)
	}
	switch *format {
	case "json":
		if groups == nil {
			groups = []dupes.Group{}
		}
		if skipped == nil {
			skipped = []string{}
		}
		e := json.NewEncoder(os.Stdout)
		e.SetIndent("", "  ")
		_ = e.Encode(map[string]any{"groups": groups, "wasted_bytes": dupes.Waste(groups), "skipped": skipped})
	case "csv":
		w := csv.NewWriter(os.Stdout)
		_ = w.Write([]string{"group", "size_bytes", "sha256", "path"})
		for i, g := range groups {
			for _, f := range g.Files {
				_ = w.Write([]string{fmt.Sprint(i + 1), fmt.Sprint(g.Size), g.Hash, f})
			}
		}
		w.Flush()
	default:
		for i, g := range groups {
			fmt.Printf("#%d  %s each, %d copies\n", i+1, human(g.Size), len(g.Files))
			for _, f := range g.Files {
				fmt.Println("   ", f)
			}
		}
		fmt.Printf("%d groups, %s could be freed. %d paths skipped (unreadable).\n", len(groups), human(dupes.Waste(groups)), len(skipped))
	}
	if *moveTo != "" {
		os.Exit(move(groups, *moveTo, *dry))
	}
}

// move relocates extra copies after a byte-for-byte check. It never overwrites and never deletes.
func move(groups []dupes.Group, dest string, dry bool) int {
	code := 0
	if !dry {
		if err := os.MkdirAll(dest, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "dupes:", err)
			return 1
		}
	}
	for gi, g := range groups {
		keep := g.Files[0]
		for k, f := range g.Files[1:] {
			ok, err := dupes.Same(keep, f)
			if err != nil || !ok {
				fmt.Fprintln(os.Stderr, "skip (not identical on re-check):", f)
				code = 1
				continue
			}
			target := filepath.Join(dest, fmt.Sprintf("g%03d-%d-%s", gi+1, k+1, filepath.Base(f)))
			if _, err := os.Lstat(target); err == nil {
				fmt.Fprintln(os.Stderr, "skip (target exists):", target)
				code = 1
				continue
			}
			if dry {
				fmt.Println("would move", f, "->", target)
				continue
			}
			if err := os.Rename(f, target); err != nil {
				fmt.Fprintln(os.Stderr, "skip (cannot move, other drive or locked):", f, err)
				code = 1
				continue
			}
			fmt.Println("moved", f, "->", target)
		}
	}
	return code
}
