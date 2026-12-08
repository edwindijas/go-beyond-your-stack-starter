package services

import "strings"

// LearningContext is the authoritative description of the task the learner is
// working on. It is built on the server from the learning path data and is the
// data of the prompt templates. Any field may be empty.
//
// The learner's user id is left out on purpose: the model does not need it.
type LearningContext struct {
	PathID int64
	TaskID int64

	TaskTitle       string
	TaskType        string
	TaskDifficulty  string
	TaskDescription string
	// Instructions is the task's question text ("Your Challenge").
	Instructions    string
	ExpectedOutcome string
	// Hints are the hints the task page shows, in order.
	Hints []string

	ConceptName        string
	ConceptDescription string
	ConceptLevel       string

	// SkillName is the skill the learning path teaches.
	SkillName string
	// SkillLevel is the learner's level in that skill.
	SkillLevel string

	// Languages lists the languages the task offers, ReferenceLanguage the
	// default one. ProgrammingLanguage is the one the learner has selected,
	// when it is one of Languages, otherwise the reference language.
	Languages         []string
	ReferenceLanguage string
	// PathLanguage is the language of the learning path. It is used when the
	// request names no language, so the chat matches the language the learner
	// solves the task in.
	PathLanguage        string
	ProgrammingLanguage string
}

const unknown = "not provided"

// withDefaults returns a copy that has the language resolved against the task's
// languages and a placeholder in the fields the prompt prints inline.
func (c LearningContext) withDefaults(selected string) LearningContext {
	c.ProgrammingLanguage = c.resolveLanguage(selected)
	for _, f := range []*string{
		&c.TaskTitle, &c.TaskType, &c.TaskDifficulty, &c.TaskDescription, &c.Instructions,
		&c.ExpectedOutcome, &c.ConceptName, &c.ConceptDescription, &c.ConceptLevel,
		&c.SkillName, &c.SkillLevel, &c.ProgrammingLanguage,
	} {
		if strings.TrimSpace(*f) == "" {
			*f = unknown
		}
	}
	return c
}

// resolveLanguage never trusts the client: a language outside the task's list
// is ignored. The order is the selected language, the path language, the
// reference language, then the first language of the task.
func (c LearningContext) resolveLanguage(selected string) string {
	for _, want := range []string{selected, c.PathLanguage} {
		if want == "" {
			continue
		}
		for _, l := range c.Languages {
			if strings.EqualFold(l, want) {
				return l
			}
		}
	}
	if c.ReferenceLanguage != "" {
		return c.ReferenceLanguage
	}
	if len(c.Languages) > 0 {
		return c.Languages[0]
	}
	return ""
}
