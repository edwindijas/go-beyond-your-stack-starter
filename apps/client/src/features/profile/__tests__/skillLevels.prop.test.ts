import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { skillLevels, type SkillLevel } from '../skillLevels';

// Feature: profile-and-skills-management, Property 11: Level label round trip
// **Validates: Requirements 12.1, 13.2**
describe('skillLevels round trip', () => {
  const levels = skillLevels.map((option) => option.value);

  it('maps every level to its label and back to the same level', () => {
    fc.assert(
      fc.property(fc.constantFrom<SkillLevel>(...levels), (level) => {
        const label = skillLevels.find((o) => o.value === level)?.label;
        expect(label).toBeDefined();
        const back = skillLevels.find((o) => o.label === label)?.value;
        expect(back).toBe(level);
      }),
      { numRuns: 100 },
    );
  });

  it('has distinct labels and distinct values', () => {
    expect(new Set(skillLevels.map((o) => o.label)).size).toBe(skillLevels.length);
    expect(new Set(levels).size).toBe(levels.length);
  });
});
