package services

import "testing"

func TestAdjustedMinutes(t *testing.T) {
	tests := []struct {
		class string
		orig  int
		want  int
	}{
		{ClassNew, 300, 300},
		{ClassAdapt, 360, 180},
		{ClassAdapt, 480, 240},
		{ClassAdapt, 15, 8},
		{ClassNoNeed, 120, 120},
		{ClassAdapt, 0, 0},
	}
	for _, tt := range tests {
		if got := adjustedMinutes(tt.class, tt.orig); got != tt.want {
			t.Errorf("adjustedMinutes(%s, %d) = %d, want %d", tt.class, tt.orig, got, tt.want)
		}
	}
}

func TestClassify(t *testing.T) {
	for status, want := range map[string]string{
		"ignore": ClassNoNeed, "adapt_and_fill_gaps": ClassAdapt, "new": ClassNew, "": ClassNew, "review": ClassNew,
	} {
		if got := classify(status); got != want {
			t.Errorf("classify(%q) = %q, want %q", status, got, want)
		}
	}
}

// analysisPath starts a path whose concepts carry the given statuses. Each
// concept has one 10 minute task. Concepts marked ignore get no task, as the
// skill gap leaves them out.
func analysisPath(t *testing.T, statuses map[int64]string) (Overview, *Service) {
	t.Helper()
	var cs []lpsvcConcept
	for id := int64(10); id < 10+int64(len(statuses)); id++ {
		cs = append(cs, lpsvcConcept{id: id, level: levelBasic, tasks: 1})
	}
	repo, gap, s := lpsvcFixture(cs)
	_ = repo
	gap.ids = nil
	for i := range gap.analysis.Concepts {
		c := &gap.analysis.Concepts[i]
		c.LearningStatus = statuses[c.ID]
		if c.LearningStatus != "ignore" {
			gap.ids = append(gap.ids, c.ID)
		}
	}
	ctx := lpsvcCtx(t, "u1")
	if len(gap.ids) == 0 {
		o, err := s.PreviewPath(ctx, lpsvcSkillID)
		if err != nil {
			t.Fatal(err)
		}
		return o, s
	}
	res := lpsvcMustStart(t, s, ctx)
	o, err := s.GetOverview(ctx, res.Path.ID)
	if err != nil {
		t.Fatal(err)
	}
	return o, s
}

func TestAnalysisNoExistingSkills(t *testing.T) {
	o, _ := analysisPath(t, map[int64]string{10: "new", 11: "new", 12: "new"})
	a := o.Analysis
	if a.Summary != (AnalysisSummary{Covered: 0, Adapt: 0, New: 3, Total: 3}) || a.Complete {
		t.Fatalf("summary = %+v complete=%v", a.Summary, a.Complete)
	}
	if o.Course.Scope.EstimatedMinutes != 30 || o.Course.Scope.OriginalMinutes != 30 || o.Course.Scope.Tasks != 3 {
		t.Fatalf("scope = %+v", o.Course.Scope)
	}
}

func TestAnalysisPartialKnowledge(t *testing.T) {
	o, _ := analysisPath(t, map[int64]string{10: "ignore", 11: "adapt_and_fill_gaps", 12: "adapt_and_fill_gaps", 13: "new"})
	a := o.Analysis
	if a.Summary != (AnalysisSummary{Covered: 1, Adapt: 2, New: 1, Total: 4}) {
		t.Fatalf("summary = %+v", a.Summary)
	}
	if len(a.Covered) != 1 || a.Covered[0].Tasks != 0 || a.Covered[0].AdjustedMinutes != 0 {
		t.Fatalf("covered = %+v", a.Covered)
	}
	for _, it := range a.Adapt {
		if it.Tasks != 1 || it.OriginalMinutes != 10 || it.AdjustedMinutes != 5 {
			t.Errorf("adapt item = %+v", it)
		}
	}
	if it := a.New[0]; it.AdjustedMinutes != 10 || it.OriginalMinutes != 10 {
		t.Errorf("new item = %+v", it)
	}
	// 3 tasks: two adapt (5 each) and one new (10).
	if s := o.Course.Scope; s.Tasks != 3 || s.EstimatedMinutes != 20 || s.OriginalMinutes != 30 {
		t.Fatalf("scope = %+v", s)
	}
}

func TestAnalysisFullyCovered(t *testing.T) {
	o, s := analysisPath(t, map[int64]string{10: "ignore", 11: "ignore"})
	if !o.Analysis.Complete || o.Analysis.Summary.Covered != 2 {
		t.Fatalf("analysis = %+v", o.Analysis.Summary)
	}
	if _, err := s.StartPath(lpsvcCtx(t, "u1"), lpsvcSkillID); err == nil {
		t.Fatal("StartPath created a path although everything is covered")
	}
}

func TestAnalysisReturningUserKeepsProgressAndDurations(t *testing.T) {
	o, s := analysisPath(t, map[int64]string{10: "adapt_and_fill_gaps", 11: "new"})
	ctx := lpsvcCtx(t, "u1")
	again, err := s.StartPath(ctx, lpsvcSkillID)
	if err != nil || again.Created || again.TaskCount != int64(o.Progress.TotalTasks) {
		t.Fatalf("second start = %+v, %v", again, err)
	}
	for i := 0; i < 2; i++ {
		o2, err := s.GetOverview(ctx, o.Path.ID)
		if err != nil {
			t.Fatal(err)
		}
		if o2.Course.Scope.EstimatedMinutes != 15 || o2.Course.Scope.OriginalMinutes != 20 {
			t.Fatalf("visit %d scope = %+v", i, o2.Course.Scope)
		}
	}
}

func TestOverviewBySkill(t *testing.T) {
	_, _, s := lpsvcFixture(lpsvcDefaultConcepts())
	ctx := lpsvcCtx(t, "u1")
	pre, err := s.GetOverviewBySkill(ctx, lpsvcSkillID)
	if err != nil || pre.Path != nil || pre.Analysis.Summary.Total != 2 {
		t.Fatalf("preview = %+v, %v", pre.Analysis.Summary, err)
	}
	res := lpsvcMustStart(t, s, ctx)
	got, err := s.GetOverviewBySkill(ctx, lpsvcSkillID)
	if err != nil || got.Path == nil || got.Path.ID != res.Path.ID {
		t.Fatalf("started = %+v, %v", got.Path, err)
	}
	if _, err := s.GetOverviewBySkill(lpsvcCtx(t, "other"), lpsvcSkillID); err != nil {
		t.Fatalf("another user previews: %v", err)
	}
	other, _ := s.GetOverviewBySkill(lpsvcCtx(t, "other"), lpsvcSkillID)
	if other.Path != nil {
		t.Fatal("another user sees the first user's path")
	}
	if _, err := s.GetOverviewBySkill(ctx, 0); err != ErrInvalidSkill {
		t.Fatalf("err = %v", err)
	}
}
