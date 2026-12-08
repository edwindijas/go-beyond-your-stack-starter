import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import type { AvailableSkill } from '../schemas/profileSchemas';
import { POPULAR_SKILL_NAMES, buildSections, searchSkills } from '../skillCatalogue';

const nameArb = fc.oneof(
  fc.constantFrom(...POPULAR_SKILL_NAMES),
  fc.stringMatching(/^[A-Za-z][A-Za-z0-9.+# ]{0,12}$/),
);

const skillsArb = fc
  .uniqueArray(fc.record({ name: nameArb, type: fc.constantFrom('language', 'tool', 'other') }), {
    selector: (s) => s.name.toLowerCase(),
    maxLength: 30,
  })
  .map((items): AvailableSkill[] => items.map((item, index) => ({ id: index + 1, ...item })));

describe('skillCatalogue properties', () => {
  it('every skill appears in exactly one section', () => {
    fc.assert(
      fc.property(skillsArb, (skills) => {
        const ids = buildSections(skills).flatMap((s) => s.skills.map((x) => x.id));
        expect([...ids].sort((a, b) => a - b)).toEqual(skills.map((s) => s.id));
      }),
    );
  });

  it('search is case-insensitive and every result contains the query', () => {
    fc.assert(
      fc.property(skillsArb, fc.stringMatching(/^[a-z.]{0,3}$/), (skills, query) => {
        const lower = searchSkills(skills, query.toLowerCase());
        const upper = searchSkills(skills, query.toUpperCase());
        expect(upper).toEqual(lower);
        for (const found of lower) {
          expect(found.name.toLowerCase()).toContain(query.toLowerCase());
        }
      }),
    );
  });
});
