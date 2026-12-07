import { describe, expect, it } from 'vitest';
import { splitSkills } from '../splitSkills';
import { parseId } from '../parseId';

const skill = (id: number, name = `S${id}`) => ({ id, name, type: 'language' });
const path = (id: number, skillId: number) => ({
  id,
  skill: skill(skillId),
  completed: false,
  started_at: '2024-01-01T00:00:00Z',
  updated_at: '2024-01-01T00:00:00Z',
});

describe('splitSkills', () => {
  it('moves started skills to continue and drops held skills from explore', () => {
    const result = splitSkills(
      [skill(1), skill(2), skill(3), skill(4)],
      [path(50, 1)],
      [{ id: 'u', skill: skill(2) }],
    );
    expect(result.continueLearning.map((p) => p.id)).toEqual([50]);
    expect(result.explore.map((s) => s.id)).toEqual([3, 4]);
  });

  it('returns everything in explore when the user has nothing', () => {
    const result = splitSkills([skill(1), skill(2)], [], []);
    expect(result.continueLearning).toEqual([]);
    expect(result.explore).toHaveLength(2);
  });
});

describe('parseId', () => {
  it.each([
    ['12', 12],
    ['0', null],
    ['-3', null],
    ['1.5', null],
    ['abc', null],
    [undefined, null],
  ])('parses %s', (input, expected) => {
    expect(parseId(input)).toBe(expected);
  });
});
