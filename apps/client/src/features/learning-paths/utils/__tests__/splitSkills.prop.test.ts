import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import type { LearnableSkill, UserPath, UserSkill } from '../../schemas/learningPathsSchemas';
import { splitSkills } from '../splitSkills';

const skill = (id: number): LearnableSkill => ({ id, name: `S${id}`, type: 'language' });
const idArb = fc.integer({ min: 1, max: 12 });

const skillsArb = fc.array(idArb).map((ids) => ids.map(skill));
const pathsArb = fc.array(fc.tuple(fc.integer({ min: 1, max: 1000 }), idArb)).map((rows) =>
  rows.map(([id, skillId]): UserPath => ({
    id,
    skill: skill(skillId),
    completed: false,
    started_at: '2024-01-01T00:00:00Z',
    updated_at: '2024-01-01T00:00:00Z',
  })),
);
const userSkillsArb = fc
  .array(idArb)
  .map((ids) => ids.map((id): UserSkill => ({ id: `u${id}`, skill: skill(id) })));

describe('splitSkills properties', () => {
  it('never lists a skill twice or in both sections, and never explores held skills', () => {
    fc.assert(
      fc.property(skillsArb, pathsArb, userSkillsArb, (skills, paths, userSkills) => {
        const { continueLearning, explore } = splitSkills(skills, paths, userSkills);
        const started = continueLearning.map((p) => p.skill.id);
        const explored = explore.map((s) => s.id);
        expect(new Set(started).size).toBe(started.length);
        expect(new Set(explored).size).toBe(explored.length);
        const held = new Set(userSkills.map((s) => s.skill.id));
        for (const id of explored) {
          expect(started).not.toContain(id);
          expect(held.has(id)).toBe(false);
        }
      }),
    );
  });
});
