// Command normalise-comparisons recomputes derived fields and formats every
// comparison.json under a catalogue root.
package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
)

func main() {
	root := "data/programming"
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	changed, total, err := run(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("normalised %d comparison files (%d rewritten)\n", total, changed)
}

// run normalises every comparison.json under root, stopping at the first
// file that cannot be read or parsed (that file is left unchanged).
func run(root string) (changed, total int, err error) {
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() || d.Name() != "comparison.json" {
			return nil
		}
		in, rerr := os.ReadFile(path)
		if rerr != nil {
			return fmt.Errorf("%s: %w", path, rerr)
		}
		out, nerr := catalogue.NormaliseComparison(in)
		if nerr != nil {
			return fmt.Errorf("%s: %w", path, nerr)
		}
		total++
		if bytes.Equal(in, out) {
			return nil
		}
		if werr := os.WriteFile(path, out, 0o644); werr != nil {
			return fmt.Errorf("%s: %w", path, werr)
		}
		changed++
		return nil
	})
	return
}
