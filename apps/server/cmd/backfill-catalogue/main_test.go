package main

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestAssignOrderFixture(t *testing.T) {
	raw, err := os.ReadFile("testdata/ordering.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Concepts []concept      `json:"concepts"`
		Expected map[string]int `json:"expected"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	// The result must not depend on the input order.
	for seed := int64(0); seed < 10; seed++ {
		cs := append([]concept(nil), fx.Concepts...)
		rand.New(rand.NewSource(seed)).Shuffle(len(cs), func(i, j int) { cs[i], cs[j] = cs[j], cs[i] })
		got := assignOrder(cs)
		for id, want := range fx.Expected {
			if got[id] != want {
				t.Errorf("seed %d: %s = %d, want %d", seed, id, got[id], want)
			}
		}
	}
}

func TestAssignOrderCycleKeepsAll(t *testing.T) {
	a, b := "prog.a", "prog.b"
	got := assignOrder([]concept{
		{ID: a, Name: "A", Level: "basic", Category: "c", Prerequisites: []string{b}},
		{ID: b, Name: "B", Level: "basic", Category: "c", Prerequisites: []string{a}},
	})
	if got[a] != 10 || got[b] != 20 {
		t.Errorf("got %v", got)
	}
}

func copyTree(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.Walk("testdata/tree", func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel("testdata/tree", p)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		return os.WriteFile(out, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func TestBackfillWritesAndIsIdempotent(t *testing.T) {
	root := copyTree(t)
	var out, errb bytes.Buffer

	if code := run([]string{"-dry-run", "-root", root}, &out, &errb); code != 0 {
		t.Fatalf("dry run: %d %s", code, errb.String())
	}
	if out.String() != "would update 4 of 4 concept files\n" {
		t.Errorf("dry run output %q", out.String())
	}
	before, _ := os.ReadFile(filepath.Join(root, "basic/alpha/concept.json"))
	if bytes.Contains(before, []byte("supported")) {
		t.Fatal("dry run wrote a file")
	}

	out.Reset()
	if code := run([]string{"-root", root}, &out, &errb); code != 0 {
		t.Fatalf("run: %d %s", code, errb.String())
	}
	got, _ := os.ReadFile(filepath.Join(root, "basic/alpha/concept.json"))
	want := string(before[:len(before)-len("\n}\n")]) +
		",\n  \"supported\": [\n    \"*\"\n  ],\n  \"learning_order\": 30\n}\n"
	if string(got) != want {
		t.Errorf("alpha:\n%s\nwant:\n%s", got, want)
	}
	// beta=10? order is beta (x/Beta) before gamma, then alpha after gamma.
	beta, _ := os.ReadFile(filepath.Join(root, "basic/beta/concept.json"))
	if !bytes.HasSuffix(beta, []byte("\"learning_order\": 10\n}\n")) {
		t.Errorf("beta: %s", beta)
	}

	out.Reset()
	if code := run([]string{"-root", root}, &out, &errb); code != 0 || out.String() != "updated 0 of 4 concept files\n" {
		t.Errorf("second run: %d %q", code, out.String())
	}
	again, _ := os.ReadFile(filepath.Join(root, "basic/alpha/concept.json"))
	if !bytes.Equal(got, again) {
		t.Error("second run changed a file")
	}
}

func TestAddFieldsRejectsOtherLastField(t *testing.T) {
	_, err := addFields([]byte("{\n  \"tags\": [],\n  \"id\": \"x\"\n}\n"), 10)
	if err == nil {
		t.Error("want error when the last field is not tags")
	}
}
