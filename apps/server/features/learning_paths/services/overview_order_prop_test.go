package services

import (
	"reflect"
	"sort"
	"testing"

	"pgregory.net/rapid"
)

// orderPropTasks draws task rows with unique ids, duplicate sequences allowed
// and random completion flags, in arbitrary input order.
func orderPropTasks(t *rapid.T, minLen int) []TaskRow {
	n := rapid.IntRange(minLen, 25).Draw(t, "n")
	ids := rapid.SliceOfNDistinct(rapid.Int64Range(1, 1000), n, n, func(v int64) int64 { return v }).Draw(t, "ids")
	tasks := make([]TaskRow, n)
	for i, id := range ids {
		tasks[i] = TaskRow{
			ID:        id,
			Sequence:  rapid.IntRange(0, 8).Draw(t, "sequence"),
			Completed: rapid.Bool().Draw(t, "completed"),
		}
	}
	return tasks
}

// TestProperty3_OrderAndStatusPartition validates Property 3.
//
// **Validates: Requirements 5.1, 5.3, 5.4, 6.2**
func TestProperty3_OrderAndStatusPartition(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		tasks := orderPropTasks(t, 0)
		original := make([]TaskRow, len(tasks))
		copy(original, tasks)

		ordered := orderTasks(tasks)
		if !reflect.DeepEqual(tasks, original) {
			t.Fatalf("orderTasks modified its input")
		}
		if len(ordered) != len(tasks) {
			t.Fatalf("length %d, want %d", len(ordered), len(tasks))
		}
		if !sort.SliceIsSorted(ordered, func(i, j int) bool {
			if ordered[i].Sequence != ordered[j].Sequence {
				return ordered[i].Sequence < ordered[j].Sequence
			}
			return ordered[i].ID < ordered[j].ID
		}) {
			t.Fatalf("not sorted by sequence then id: %+v", ordered)
		}

		// Permutation invariance.
		shuffled := rapid.Permutation(tasks).Draw(t, "permutation")
		if got := orderTasks(shuffled); !reflect.DeepEqual(got, ordered) {
			t.Fatalf("order differs for a permutation:\n got %+v\nwant %+v", got, ordered)
		}

		// Status partition.
		items := statusOf(tasks)
		if len(items) != len(ordered) {
			t.Fatalf("items %d, want %d", len(items), len(ordered))
		}
		var current, completed, upcoming int
		firstIncompleteID := int64(-1)
		for _, r := range ordered {
			if !r.Completed {
				firstIncompleteID = r.ID
				break
			}
		}
		for i, it := range items {
			if it.ID != ordered[i].ID {
				t.Fatalf("item %d id %d, want %d", i, it.ID, ordered[i].ID)
			}
			switch it.Status {
			case TaskStatusCurrent:
				current++
				if it.ID != firstIncompleteID {
					t.Fatalf("current id %d, want first incomplete %d", it.ID, firstIncompleteID)
				}
			case TaskStatusCompleted:
				completed++
				if !ordered[i].Completed {
					t.Fatalf("incomplete task %d marked completed", it.ID)
				}
			case TaskStatusUpcoming:
				upcoming++
				if ordered[i].Completed {
					t.Fatalf("completed task %d marked upcoming", it.ID)
				}
			default:
				t.Fatalf("unknown status %q", it.Status)
			}
			if ordered[i].Completed && it.Status != TaskStatusCompleted {
				t.Fatalf("completed task %d has status %q", it.ID, it.Status)
			}
		}
		if current+completed+upcoming != len(tasks) {
			t.Fatalf("partition does not cover the list: %d+%d+%d != %d", current, completed, upcoming, len(tasks))
		}
		if firstIncompleteID != -1 && current != 1 {
			t.Fatalf("current count %d, want 1", current)
		}
		if firstIncompleteID == -1 && current != 0 {
			t.Fatalf("current count %d with all completed, want 0", current)
		}
	})
}

// TestProperty4_TaskNavigation validates Property 4.
//
// **Validates: Requirements 6.4, 6.5**
func TestProperty4_TaskNavigation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ordered := orderTasks(orderPropTasks(t, 1))

		i := rapid.IntRange(0, len(ordered)-1).Draw(t, "index")
		prev, next, ok := neighbours(ordered, ordered[i].ID)
		if !ok {
			t.Fatalf("task %d not found", ordered[i].ID)
		}
		if i == 0 {
			if prev != nil {
				t.Fatalf("prev = %d at first index, want nil", *prev)
			}
		} else if prev == nil || *prev != ordered[i-1].ID {
			t.Fatalf("prev = %v, want %d", prev, ordered[i-1].ID)
		}
		if i == len(ordered)-1 {
			if next != nil {
				t.Fatalf("next = %d at last index, want nil", *next)
			}
		} else if next == nil || *next != ordered[i+1].ID {
			t.Fatalf("next = %v, want %d", next, ordered[i+1].ID)
		}

		// An id outside the list reports not found. Ids are within 1..1000.
		prev, next, ok = neighbours(ordered, 1001)
		if ok || prev != nil || next != nil {
			t.Fatalf("unknown id: ok=%v prev=%v next=%v", ok, prev, next)
		}
	})
}
