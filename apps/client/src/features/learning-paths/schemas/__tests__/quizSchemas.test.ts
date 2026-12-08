import { describe, expect, it } from 'vitest';
import { taskOverviewSchema } from '../overviewSchemas';
import { questionSchema, verdictSchema } from '../quizSchemas';
import { taskOverviewFixture } from './testdata/overviewFixtures';
import {
  correctVerdictFixture,
  incorrectVerdictFixture,
  questionFixture,
} from './testdata/quizFixtures';

describe('questionSchema', () => {
  it('parses a valid question', () => {
    expect(questionSchema.parse(questionFixture)).toEqual(questionFixture);
  });
  it('rejects fewer than two options', () => {
    const one = { ...questionFixture, options: questionFixture.options.slice(0, 1) };
    expect(questionSchema.safeParse(one).success).toBe(false);
  });
  it('rejects an option without code', () => {
    const bad = { ...questionFixture, options: [{ id: 'a' }, { id: 'b', code: 'x' }] };
    expect(questionSchema.safeParse(bad).success).toBe(false);
  });
});

describe('verdictSchema', () => {
  it('parses incorrect and correct verdicts', () => {
    expect(verdictSchema.parse(incorrectVerdictFixture)).toEqual(incorrectVerdictFixture);
    expect(verdictSchema.parse(correctVerdictFixture)).toEqual(correctVerdictFixture);
  });
  it.each(['correct', 'explanation', 'task'])('rejects a verdict missing %s', (key) => {
    const bad: Record<string, unknown> = { ...correctVerdictFixture };
    delete bad[key];
    expect(verdictSchema.safeParse(bad).success).toBe(false);
  });
});

describe('taskOverviewSchema detail', () => {
  it('accepts null detail and rejects missing detail', () => {
    expect(taskOverviewSchema.safeParse({ ...taskOverviewFixture, detail: null }).success).toBe(
      true,
    );
    const rest: Record<string, unknown> = { ...taskOverviewFixture };
    delete rest.detail;
    expect(taskOverviewSchema.safeParse(rest).success).toBe(false);
  });
});
