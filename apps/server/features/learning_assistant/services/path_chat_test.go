package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/internal/llm"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/internal/llm/prompts"
)

type fakePaths struct {
	pc    PathContext
	err   error
	calls int
}

func (f *fakePaths) PathContext(context.Context, int64) (PathContext, error) {
	f.calls++
	return f.pc, f.err
}

func pathService(paths *fakePaths, gen *fakeGen) *Service {
	lib, err := prompts.Default()
	if err != nil {
		panic(err)
	}
	return New(&fakeTasks{}, gen, lib).WithPathSource(paths)
}

func samplePath() PathContext {
	return PathContext{
		SkillName: "C#", Language: "csharp", Difficulty: "intermediate", Started: true,
		ExistingSkills: []PathSkill{{Name: "JavaScript", Level: "advanced"}},
		Covered:        1, Adapt: 1, New: 1, Total: 3,
		CoveredConcepts: []PathConcept{{Name: "Boolean logic", RequiredLevel: "basic", ExistingSkill: "JavaScript", CurrentLevel: "advanced", SimilarityPct: 95}},
		AdaptConcepts:   []PathConcept{{Name: "Classes", RequiredLevel: "basic", ExistingSkill: "JavaScript", CurrentLevel: "advanced", SimilarityPct: 70, Tasks: 2, AdjustedMinutes: 90}},
		NewConcepts:     []PathConcept{{Name: "LINQ", RequiredLevel: "intermediate", SimilarityPct: -1, Tasks: 1, AdjustedMinutes: 30}},
		Tasks:           3, CompletedTasks: 1, RemainingTasks: 2, ProgressPercent: 33,
		EstimatedMinutes: 120, OriginalMinutes: 180, Stage: "basic",
	}
}

func TestChatPathSummaryUsesTheAnalysis(t *testing.T) {
	gen := &fakeGen{reply: "Summary."}
	got, err := pathService(&fakePaths{pc: samplePath()}, gen).ChatPath(context.Background(), 5, ChatInput{})
	if err != nil || got.Content != "Summary." {
		t.Fatalf("got %+v, %v", got, err)
	}
	for _, want := range []string{
		"Target skill: C#", "JavaScript (advanced)", "1 no_need, 1 adapt, 1 new, 3 concepts",
		"Classes (requires basic; learner knows JavaScript at advanced, 70% similar; 2 tasks, 1h 30m)",
		"LINQ (requires intermediate; 1 tasks, 30m)", "Boolean logic", "2h (original task time 3h",
		"1 done, 2 left, 33 percent", "summarise the learning path",
	} {
		if !strings.Contains(gen.req.System, want) {
			t.Errorf("system prompt lacks %q\n%s", want, gen.req.System)
		}
	}
	if len(gen.req.Messages) != 1 || gen.req.Messages[0].Role != llm.RoleUser {
		t.Fatalf("messages = %+v", gen.req.Messages)
	}
}

func TestChatPathFollowUp(t *testing.T) {
	gen := &fakeGen{reply: "ok"}
	_, err := pathService(&fakePaths{pc: samplePath()}, gen).ChatPath(context.Background(), 5, ChatInput{
		Messages: []llm.Message{{Role: llm.RoleAssistant, Content: "Intro"}, user("why adapt classes?")},
	})
	if err != nil {
		t.Fatal(err)
	}
	m := gen.req.Messages
	if len(m) != 3 || m[0].Role != llm.RoleUser || m[2].Content != "why adapt classes?" {
		t.Fatalf("messages = %+v", m)
	}
	if !strings.Contains(gen.req.System, "answer the learner's latest message") || strings.Contains(gen.req.System, "summarise the learning path") {
		t.Error("expected the answer turn")
	}
}

func TestChatPathPreviewHasNoDuration(t *testing.T) {
	pc := samplePath()
	pc.Started, pc.Tasks, pc.CompletedTasks, pc.RemainingTasks, pc.EstimatedMinutes = false, 0, 0, 0, 0
	gen := &fakeGen{reply: "ok"}
	if _, err := pathService(&fakePaths{pc: pc}, gen).ChatPath(context.Background(), 5, ChatInput{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gen.req.System, "No tasks exist yet") || strings.Contains(gen.req.System, "Estimated time") {
		t.Errorf("prompt = %s", gen.req.System)
	}
}

func TestChatPathNoAnalysisAndEverythingCovered(t *testing.T) {
	gen := &fakeGen{reply: "ok"}
	s := pathService(&fakePaths{pc: PathContext{SkillName: "Go"}}, gen)
	if _, err := s.ChatPath(context.Background(), 5, ChatInput{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gen.req.System, "no results are available yet") || !strings.Contains(gen.req.System, "no skill that applies") {
		t.Errorf("prompt = %s", gen.req.System)
	}
	s = pathService(&fakePaths{pc: PathContext{SkillName: "Go", Covered: 4, Total: 4}}, gen)
	if _, err := s.ChatPath(context.Background(), 5, ChatInput{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gen.req.System, "no learning is needed") {
		t.Errorf("prompt = %s", gen.req.System)
	}
}

func TestChatPathListsAreCapped(t *testing.T) {
	pc := PathContext{SkillName: "Go", New: 100, Total: 100}
	for i := 0; i < 100; i++ {
		pc.NewConcepts = append(pc.NewConcepts, PathConcept{Name: "c", RequiredLevel: "basic", SimilarityPct: -1})
	}
	gen := &fakeGen{reply: "ok"}
	if _, err := pathService(&fakePaths{pc: pc}, gen).ChatPath(context.Background(), 5, ChatInput{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gen.req.System, "and 75 more") {
		t.Error("expected the overflow count")
	}
}

func TestChatPathErrors(t *testing.T) {
	gen := &fakeGen{reply: "x"}
	paths := &fakePaths{err: ErrPathNotFound}
	s := pathService(paths, gen)
	if _, err := s.ChatPath(context.Background(), 5, ChatInput{}); !errors.Is(err, ErrPathNotFound) {
		t.Fatalf("err = %v", err)
	}
	if _, err := s.ChatPath(context.Background(), 0, ChatInput{}); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("err = %v", err)
	}
	if _, err := s.ChatPath(context.Background(), 5, ChatInput{Messages: []llm.Message{{Role: "system", Content: "x"}}}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("err = %v", err)
	}
	if gen.calls != 0 {
		t.Fatal("the model was called")
	}
	lib, _ := prompts.Default()
	if _, err := New(&fakeTasks{}, gen, lib).ChatPath(context.Background(), 5, ChatInput{}); !errors.Is(err, ErrPathNotFound) {
		t.Fatalf("no source: err = %v", err)
	}
	gen.err = llm.ErrProvider
	paths.err = nil
	if _, err := s.ChatPath(context.Background(), 5, ChatInput{}); !errors.Is(err, llm.ErrProvider) {
		t.Fatalf("err = %v", err)
	}
}
