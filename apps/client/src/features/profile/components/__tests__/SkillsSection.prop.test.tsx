import { render, screen, within } from '@testing-library/react';
import fc from 'fast-check';
import { ThemeProvider } from 'styled-components';
import { vi } from 'vitest';
import { theme } from '@/theme';
import type { UserSkillEntry } from '../../schemas/profileSchemas';
import { skillLevels } from '../../skillLevels';
import { SkillsSection } from '../SkillsSection';

// Feature: profile-and-skills-management, Property 12: Skills list rendering
// **Validates: Requirements 9.8, 12.1, 12.3, 12.5**

const levelArb = fc.constantFrom(...skillLevels.map((level) => level.value));

// Names and ids are built from the index so they are unique, and names never
// collide with UI text such as "Locked", "Edit" or a level label.
const skillsArb = fc
  .array(
    fc.record({
      suffix: fc.stringMatching(/^[a-z]{3,8}$/),
      uuid: fc.uuid(),
      level: levelArb,
      locked: fc.boolean(),
    }),
    { maxLength: 12 },
  )
  .map((items): UserSkillEntry[] =>
    items.map((item, index) => ({
      id: `entry-${index}-${item.uuid}`,
      skill: { id: index + 1, name: `Skill_${index}_${item.suffix}`, type: 'language' },
      skill_level: item.level,
      locked: item.locked,
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
    })),
  );

describe('SkillsSection properties', () => {
  it('Property 12: renders one card per entry, in order, with category, level label and Locked iff locked, and no ids', () => {
    fc.assert(
      fc.property(skillsArb, (skills) => {
        const { container, unmount } = render(
          <ThemeProvider theme={theme}>
            <SkillsSection skills={skills} onAdd={vi.fn()} onEdit={vi.fn()} />
          </ThemeProvider>,
        );
        try {
          const rows = screen.queryAllByRole('listitem');
          expect(rows).toHaveLength(skills.length);

          skills.forEach((skill, index) => {
            const row = rows[index];
            const label = skillLevels.find((level) => level.value === skill.skill_level)?.label;
            expect(within(row).getByText(skill.skill.name)).toBeInTheDocument();
            const meta = ['Language', label as string, skill.locked ? 'Locked' : null]
              .filter(Boolean)
              .join(' · ');
            expect(within(row).getByText(meta)).toBeInTheDocument();
          });

          const text = container.textContent ?? '';
          skills.forEach((skill) => {
            expect(text).not.toContain(skill.id);
          });
        } finally {
          unmount();
        }
      }),
      { numRuns: 100 },
    );
  });
});
