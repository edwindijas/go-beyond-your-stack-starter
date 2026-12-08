// Command backfill-catalogue adds "supported" and "learning_order" to every
// concept.json under the programming catalogue.
//
// Usage: backfill-catalogue [-dry-run] [-root dir] [-review file] [-skills file]
//
// Every file receives "supported": ["*"] and a "learning_order" in steps of 10.
// Values are assigned per level, following a topological sort over parent_id
// and prerequisites edges. The smallest (category, name, id) key goes first
// among the ready concepts. Files that already carry both fields are left
// alone, so a second run changes nothing. Only concept.json files are read or
// written.
//
// With -review, the command also writes a markdown list of concepts whose
// snippets.json omits tutor languages. It does not change "supported" for them.
package main

import (
	"bytes"
	"container/heap"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
)

// step is the gap between consecutive learning_order values.
const step = 10

// concept holds the fields the ordering needs.
type concept struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Level         string   `json:"level"`
	Category      string   `json:"category"`
	ParentID      *string  `json:"parent_id"`
	Prerequisites []string `json:"prerequisites"`
}

// file is a concept.json found on disk.
type file struct {
	path    string
	data    []byte
	concept concept
	has     int // number of the two new fields already present (0 to 2)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("backfill-catalogue", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dry := fs.Bool("dry-run", false, "print how many files would change and write nothing")
	root := fs.String("root", "data/programming", "programming catalogue root")
	review := fs.String("review", "", "write the supported review list (markdown) to this file")
	skills := fs.String("skills", "data/lang/skills.json", "skills.json used to find tutor languages")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprintln(stderr, "usage: backfill-catalogue [-dry-run] [-root dir] [-review file] [-skills file]")
		return 2
	}
	files, err := readFiles(*root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	changed, err := backfill(files, *dry)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	verb := "updated"
	if *dry {
		verb = "would update"
	}
	fmt.Fprintf(stdout, "%s %d of %d concept files\n", verb, changed, len(files))

	if *review != "" {
		if err := writeReview(*root, *skills, *review, files); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintf(stdout, "wrote review list to %s\n", *review)
	}
	return 0
}

// readFiles loads every concept.json under root, sorted by path.
func readFiles(root string) ([]file, error) {
	var files []file
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Name() != catalogue.ConceptFileName {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var c concept
		if err := json.Unmarshal(data, &c); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		keys, err := topLevelKeys(data)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		f := file{path: p, data: data, concept: c}
		for _, k := range keys {
			if k == "supported" || k == "learning_order" {
				f.has++
			}
		}
		files = append(files, f)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", root, err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no %s files under %s", catalogue.ConceptFileName, root)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	return files, nil
}

// backfill adds the two fields to every file that lacks both and returns the
// number of files changed (or that would change, with dry set).
func backfill(files []file, dry bool) (int, error) {
	concepts := make([]concept, len(files))
	for i, f := range files {
		concepts[i] = f.concept
	}
	orders := assignOrder(concepts)

	changed := 0
	out := make([][]byte, len(files))
	for i, f := range files {
		switch f.has {
		case 2:
			continue
		case 1:
			return 0, fmt.Errorf("%s: has only one of supported and learning_order", f.path)
		}
		data, err := addFields(f.data, orders[f.concept.ID])
		if err != nil {
			return 0, fmt.Errorf("%s: %w", f.path, err)
		}
		out[i] = data
		changed++
	}
	if dry {
		return changed, nil
	}
	for i, f := range files {
		if out[i] == nil {
			continue
		}
		if err := os.WriteFile(f.path, out[i], 0o644); err != nil {
			return 0, err
		}
	}
	return changed, nil
}

// addFields appends the two fields after the last field, which must be
// "tags". The rest of the file stays byte for byte as it was.
func addFields(data []byte, order int) ([]byte, error) {
	keys, err := topLevelKeys(data)
	if err != nil {
		return nil, err
	}
	if len(keys) == 0 || keys[len(keys)-1] != "tags" {
		return nil, errors.New(`last field is not "tags"`)
	}
	const tail = "\n}\n"
	if !bytes.HasSuffix(data, []byte(tail)) {
		return nil, errors.New("file does not end with a closing brace and a newline")
	}
	body := data[:len(data)-len(tail)]
	var b bytes.Buffer
	b.Write(body)
	fmt.Fprintf(&b, ",\n  \"supported\": [\n    \"*\"\n  ],\n  \"learning_order\": %d\n}\n", order)
	res := b.Bytes()
	if !json.Valid(res) {
		return nil, errors.New("result is not valid JSON")
	}
	return res, nil
}

// topLevelKeys returns the keys of a JSON object in file order.
func topLevelKeys(data []byte) ([]string, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, errors.New("not a JSON object")
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := tok.(string)
		if !ok {
			return nil, errors.New("unexpected token in object")
		}
		keys = append(keys, key)
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return nil, err
		}
	}
	return keys, nil
}

// assignOrder returns learning_order per concept ID: 10, 20, ... per level.
// Within a level, concepts are taken by topological sort over parent_id and
// prerequisites edges, smallest (category, name, id) first among the ready
// ones. Edges to other levels are ignored, because level order already
// satisfies them. Concepts in a cycle follow the rest, in key order.
func assignOrder(concepts []concept) map[string]int {
	byLevel := map[string][]concept{}
	for _, c := range concepts {
		byLevel[c.Level] = append(byLevel[c.Level], c)
	}
	orders := make(map[string]int, len(concepts))
	for _, list := range byLevel {
		for i, c := range sortLevel(list) {
			orders[c.ID] = (i + 1) * step
		}
	}
	return orders
}

func less(a, b concept) bool {
	if a.Category != b.Category {
		return a.Category < b.Category
	}
	if a.Name != b.Name {
		return a.Name < b.Name
	}
	return a.ID < b.ID
}

// sortLevel orders the concepts of one level.
func sortLevel(list []concept) []concept {
	byID := make(map[string]concept, len(list))
	for _, c := range list {
		byID[c.ID] = c
	}
	indeg := make(map[string]int, len(list))
	next := map[string][]string{}
	for _, c := range list {
		deps := append([]string(nil), c.Prerequisites...)
		if c.ParentID != nil {
			deps = append(deps, *c.ParentID)
		}
		seen := map[string]bool{}
		for _, d := range deps {
			if _, ok := byID[d]; !ok || d == c.ID || seen[d] {
				continue
			}
			seen[d] = true
			indeg[c.ID]++
			next[d] = append(next[d], c.ID)
		}
	}
	h := &conceptHeap{}
	for _, c := range list {
		if indeg[c.ID] == 0 {
			heap.Push(h, c)
		}
	}
	out := make([]concept, 0, len(list))
	done := map[string]bool{}
	for h.Len() > 0 {
		c := heap.Pop(h).(concept)
		out = append(out, c)
		done[c.ID] = true
		for _, n := range next[c.ID] {
			indeg[n]--
			if indeg[n] == 0 {
				heap.Push(h, byID[n])
			}
		}
	}
	if len(out) < len(list) {
		var rest []concept
		for _, c := range list {
			if !done[c.ID] {
				rest = append(rest, c)
			}
		}
		sort.Slice(rest, func(i, j int) bool { return less(rest[i], rest[j]) })
		out = append(out, rest...)
	}
	return out
}

type conceptHeap []concept

func (h conceptHeap) Len() int           { return len(h) }
func (h conceptHeap) Less(i, j int) bool { return less(h[i], h[j]) }
func (h conceptHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *conceptHeap) Push(x any)        { *h = append(*h, x.(concept)) }
func (h *conceptHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

// writeReview writes the list of concepts whose snippets.json lacks tutor
// languages.
func writeReview(root, skillsPath, dest string, files []file) error {
	langs, issues := catalogue.LoadLanguages(skillsPath)
	for _, is := range issues {
		if is.IsError() && len(langs) == 0 {
			return fmt.Errorf("%s: %s", is.Path, is.Message)
		}
	}
	type row struct {
		id, path string
		missing  []string
	}
	var rows []row
	noSnippets := 0
	for _, f := range files {
		dir := filepath.Dir(f.path)
		data, err := os.ReadFile(filepath.Join(dir, "snippets.json"))
		var present map[string]json.RawMessage
		if err == nil {
			if err := json.Unmarshal(data, &present); err != nil {
				return fmt.Errorf("%s: %w", filepath.Join(dir, "snippets.json"), err)
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		} else {
			noSnippets++
		}
		var missing []string
		for _, l := range langs {
			if _, ok := present[l.Key]; !ok {
				missing = append(missing, l.Key)
			}
		}
		if len(missing) > 0 {
			rel, _ := filepath.Rel(root, dir)
			rows = append(rows, row{f.concept.ID, filepath.ToSlash(rel), missing})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].id < rows[j].id })

	keys := make([]string, len(langs))
	for i, l := range langs {
		keys[i] = l.Key
	}
	var b strings.Builder
	b.WriteString("# Supported review list\n\n")
	b.WriteString("Concepts whose `snippets.json` omits at least one tutor language. ")
	b.WriteString("A missing language hints that the concept may not apply to it, so `supported` may need narrowing. ")
	b.WriteString("Every concept is `supported: [\"*\"]` for now. This list is a starting point for content review and changes nothing.\n\n")
	fmt.Fprintf(&b, "- Tutor languages checked: %s\n", strings.Join(keys, ", "))
	fmt.Fprintf(&b, "- Concepts: %d\n", len(files))
	fmt.Fprintf(&b, "- Concepts missing at least one language: %d\n", len(rows))
	if noSnippets > 0 {
		fmt.Fprintf(&b, "- Concepts with no `snippets.json`: %d\n", noSnippets)
	}
	b.WriteString("\n| Concept | Directory | Missing languages |\n|---|---|---|\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "| `%s` | `%s` | %s |\n", r.id, r.path, strings.Join(r.missing, ", "))
	}
	return os.WriteFile(dest, []byte(b.String()), 0o644)
}
