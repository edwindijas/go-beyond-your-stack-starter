// Feature: task-workspace-redesign, Property 11
// Validates: Requirements 11.1, 11.2
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { draftOf, draftsReducer, initialDrafts, type DraftsAction } from '../drafts';

const languages = ['python', 'java', 'cpp', 'go'];

const action = fc.oneof<fc.Arbitrary<DraftsAction>[]>(
  fc.string({ maxLength: 20 }).map((text): DraftsAction => ({ type: 'edit', text })),
  fc
    .constantFrom(...languages)
    .map((language): DraftsAction => ({ type: 'switchLanguage', language })),
);

describe('draftsReducer (property)', () => {
  it('keeps the last edited text per language and restores it on switching back', () => {
    fc.assert(
      fc.property(
        fc.constantFrom(...languages),
        fc.array(action, { maxLength: 40 }),
        (start, actions) => {
          // Model: a plain map updated by the same actions.
          let selected = start;
          const model = new Map<string, string>();
          let state = initialDrafts(start);

          for (const a of actions) {
            state = draftsReducer(state, a);
            if (a.type === 'edit') {
              model.set(selected, a.text);
            } else if (a.type === 'switchLanguage') {
              selected = a.language;
            }
            expect(state.language).toBe(selected);
            expect(draftOf(state)).toBe(model.get(selected) ?? '');
          }

          // Switching away and back restores every language's draft.
          for (const lang of languages) {
            const there = draftsReducer(state, { type: 'switchLanguage', language: lang });
            expect(draftOf(there)).toBe(model.get(lang) ?? '');
            const back = draftsReducer(there, { type: 'switchLanguage', language: selected });
            expect(draftOf(back)).toBe(model.get(selected) ?? '');
          }
        },
      ),
      { numRuns: 100 },
    );
  });
});
