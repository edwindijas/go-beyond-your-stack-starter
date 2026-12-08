package services

import (
	"container/heap"
	"log/slog"
	"sort"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

// programmingCatalogue is the catalogue name of the general concepts.
const programmingCatalogue = "programming"

// orderKey is the tie-break key of a concept: level, then general concepts
// before skill concepts, then learning_order, then id (ConceptRow carries no
// code, and the id is unique).
type orderKey struct {
	level     int
	catalogue int
	order     int
	id        int64
}

func keyOf(r repositories.ConceptRow) orderKey {
	cat := 1
	if r.Catalogue == programmingCatalogue {
		cat = 0
	}
	return orderKey{level: r.Level.Rank(), catalogue: cat, order: r.LearningOrder, id: r.ID}
}

func (a orderKey) less(b orderKey) bool {
	if a.level != b.level {
		return a.level < b.level
	}
	if a.catalogue != b.catalogue {
		return a.catalogue < b.catalogue
	}
	if a.order != b.order {
		return a.order < b.order
	}
	return a.id < b.id
}

// readyHeap is a min-heap of row indexes ordered by key.
type readyHeap struct {
	idx  []int
	keys []orderKey
}

func (h readyHeap) Len() int           { return len(h.idx) }
func (h readyHeap) Less(i, j int) bool { return h.keys[h.idx[i]].less(h.keys[h.idx[j]]) }
func (h readyHeap) Swap(i, j int)      { h.idx[i], h.idx[j] = h.idx[j], h.idx[i] }
func (h *readyHeap) Push(x any)        { h.idx = append(h.idx, x.(int)) }
func (h *readyHeap) Pop() any {
	n := len(h.idx)
	v := h.idx[n-1]
	h.idx = h.idx[:n-1]
	return v
}

// orderConcepts returns rows in learning order: a topological sort over the
// edges whose ends are both in rows, taking the smallest ready key first.
// Edges are the prerequisite pairs plus parent -> child links. Rows left in a
// cycle are appended in key order and a warning is logged. The input slices
// are not modified.
func orderConcepts(rows []repositories.ConceptRow, edges []repositories.Pair) []repositories.ConceptRow {
	n := len(rows)
	pos := make(map[int64]int, n)
	keys := make([]orderKey, n)
	for i, r := range rows {
		pos[r.ID] = i
		keys[i] = keyOf(r)
	}

	succ := make([][]int, n)
	indeg := make([]int, n)
	seen := make(map[[2]int]struct{})
	addEdge := func(from, to int) {
		if from == to {
			return
		}
		e := [2]int{from, to}
		if _, dup := seen[e]; dup {
			return
		}
		seen[e] = struct{}{}
		succ[from] = append(succ[from], to)
		indeg[to]++
	}
	for _, p := range edges {
		from, ok1 := pos[p.PrerequisiteID]
		to, ok2 := pos[p.ConceptID]
		if ok1 && ok2 {
			addEdge(from, to)
		}
	}
	for i, r := range rows {
		if r.ParentID == nil {
			continue
		}
		if from, ok := pos[*r.ParentID]; ok {
			addEdge(from, i)
		}
	}

	h := &readyHeap{keys: keys}
	for i := 0; i < n; i++ {
		if indeg[i] == 0 {
			h.idx = append(h.idx, i)
		}
	}
	heap.Init(h)

	out := make([]repositories.ConceptRow, 0, n)
	done := make([]bool, n)
	for h.Len() > 0 {
		i := heap.Pop(h).(int)
		done[i] = true
		out = append(out, rows[i])
		for _, s := range succ[i] {
			indeg[s]--
			if indeg[s] == 0 {
				heap.Push(h, s)
			}
		}
	}

	if len(out) < n {
		rest := make([]int, 0, n-len(out))
		for i := 0; i < n; i++ {
			if !done[i] {
				rest = append(rest, i)
			}
		}
		sort.Slice(rest, func(a, b int) bool { return keys[rest[a]].less(keys[rest[b]]) })
		ids := make([]int64, 0, len(rest))
		for _, i := range rest {
			out = append(out, rows[i])
			ids = append(ids, rows[i].ID)
		}
		slog.Warn("dependency cycle among concepts; appended in key order", "count", len(rest), "concept_ids", ids)
	}
	return out
}
