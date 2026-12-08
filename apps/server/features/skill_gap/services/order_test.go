package services

import (
	"reflect"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

func ids(rows []repositories.ConceptRow) []int64 {
	out := make([]int64, len(rows))
	for i, r := range rows {
		out[i] = r.ID
	}
	return out
}

func row(id int64, l repositories.Level, cat string, lo int) repositories.ConceptRow {
	return repositories.ConceptRow{ID: id, Level: l, Catalogue: cat, LearningOrder: lo}
}

func TestOrderConcepts_LevelFirst(t *testing.T) {
	rows := []repositories.ConceptRow{
		row(1, repositories.LevelAdvanced, "programming", 1),
		row(2, repositories.LevelBasic, "programming", 9),
		row(3, repositories.LevelIntermediate, "programming", 1),
	}
	if got, want := ids(orderConcepts(rows, nil)), []int64{2, 3, 1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestOrderConcepts_GeneralBeforeSkillAtSameLevel(t *testing.T) {
	rows := []repositories.ConceptRow{
		row(1, repositories.LevelBasic, "react", 1),
		row(2, repositories.LevelBasic, "programming", 50),
	}
	if got, want := ids(orderConcepts(rows, nil)), []int64{2, 1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestOrderConcepts_PrerequisiteBeatsLowerLearningOrder(t *testing.T) {
	rows := []repositories.ConceptRow{
		row(1, repositories.LevelBasic, "programming", 1),
		row(2, repositories.LevelBasic, "programming", 2),
	}
	// 1 requires 2, although 1 has the lower learning_order.
	edges := []repositories.Pair{{ConceptID: 1, PrerequisiteID: 2}}
	if got, want := ids(orderConcepts(rows, edges)), []int64{2, 1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestOrderConcepts_ParentBeforeChild(t *testing.T) {
	parent := int64(2)
	child := row(1, repositories.LevelBasic, "programming", 1)
	child.ParentID = &parent
	rows := []repositories.ConceptRow{child, row(2, repositories.LevelBasic, "programming", 5)}
	if got, want := ids(orderConcepts(rows, nil)), []int64{2, 1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestOrderConcepts_EdgesOutsideRowsIgnored(t *testing.T) {
	rows := []repositories.ConceptRow{
		row(1, repositories.LevelBasic, "programming", 1),
		row(2, repositories.LevelBasic, "programming", 2),
	}
	edges := []repositories.Pair{{ConceptID: 1, PrerequisiteID: 99}, {ConceptID: 98, PrerequisiteID: 2}}
	if got, want := ids(orderConcepts(rows, edges)), []int64{1, 2}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestOrderConcepts_CycleFallbackKeepsAllRows(t *testing.T) {
	rows := []repositories.ConceptRow{
		row(1, repositories.LevelBasic, "programming", 1),
		row(2, repositories.LevelBasic, "programming", 2),
		row(3, repositories.LevelBasic, "programming", 3),
		row(4, repositories.LevelBasic, "programming", 4),
	}
	// 2 and 3 form a cycle; 4 depends on 3 so it also stays blocked.
	edges := []repositories.Pair{
		{ConceptID: 2, PrerequisiteID: 3},
		{ConceptID: 3, PrerequisiteID: 2},
		{ConceptID: 4, PrerequisiteID: 3},
	}
	if got, want := ids(orderConcepts(rows, edges)), []int64{1, 2, 3, 4}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestOrderConcepts_Empty(t *testing.T) {
	if got := orderConcepts(nil, nil); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}
