import fc from 'fast-check';
import { describe, it } from 'vitest';
import { questionSchema, verdictSchema } from '../quizSchemas';
import { taskWorkspaceOverviewFixture } from './testdata/taskFixtures';

const questionArb = fc.record({
  question: fc.string(),
  options: fc.array(fc.record({ id: fc.string(), code: fc.string() }), {
    minLength: 2,
    maxLength: 8,
  }),
});
const verdictArb = fc.record({
  correct: fc.boolean(),
  explanation: fc.string(),
  task: fc.constantFrom(null, taskWorkspaceOverviewFixture),
});

describe('quiz schema properties', () => {
  // Feature: task-solving-verification, Property 14
  // **Validates: Requirements 8.16**
  it('accepts valid questions and rejects them when a required field is removed', () => {
    fc.assert(
      fc.property(questionArb, fc.constantFrom('question', 'options'), (q, key) => {
        if (!questionSchema.safeParse(q).success) return false;
        const bad: Record<string, unknown> = { ...q };
        delete bad[key];
        return !questionSchema.safeParse(bad).success;
      }),
      { numRuns: 100 },
    );
  });
  it('accepts valid verdicts and rejects them when a required field is removed', () => {
    fc.assert(
      fc.property(verdictArb, fc.constantFrom('correct', 'explanation', 'task'), (v, key) => {
        if (!verdictSchema.safeParse(v).success) return false;
        const bad: Record<string, unknown> = { ...v };
        delete bad[key];
        return !verdictSchema.safeParse(bad).success;
      }),
      { numRuns: 100 },
    );
  });
});
