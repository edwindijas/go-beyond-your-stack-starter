import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import fc from 'fast-check';
import { ThemeProvider } from 'styled-components';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import type { UserSkillEntry } from '../../schemas/profileSchemas';
import { skillLevels } from '../../skillLevels';
import { EditSkillModal, LOCKED_SKILL_MESSAGE } from '../EditSkillModal';

vi.mock('../../api/profileApi', () => ({
  profileApi: {
    getProfile: vi.fn(),
    updateProfile: vi.fn(),
    listAvailableSkills: vi.fn(),
    addSkill: vi.fn(),
    updateSkill: vi.fn(),
    removeSkill: vi.fn(),
  },
}));

const levelArb = fc.constantFrom(...skillLevels.map((l) => l.value));

const entryArb: fc.Arbitrary<UserSkillEntry> = fc.record({
  id: fc.uuid(),
  skill: fc.record({
    id: fc.integer({ min: 1, max: 100000 }),
    name: fc.stringMatching(/^[A-Za-z][A-Za-z0-9]{2,15}$/),
    type: fc.constantFrom('language', 'framework', 'tool'),
  }),
  skill_level: levelArb,
  locked: fc.boolean(),
  created_at: fc.constant('2026-01-01T00:00:00Z'),
  updated_at: fc.constant('2026-01-01T00:00:00Z'),
});

const renderModal = (skill: UserSkillEntry) =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ThemeProvider theme={theme}>
        <EditSkillModal open skill={skill} onClose={vi.fn()} onSuccess={vi.fn()} />
      </ThemeProvider>
    </QueryClientProvider>,
  );

const radioFor = (value: string) => {
  const label = skillLevels.find((l) => l.value === value)!.label;
  return screen.getByRole('radio', { name: label }) as HTMLInputElement;
};

afterEach(cleanup);

describe('EditSkillModal properties', () => {
  // Feature: profile-and-skills-management, Property 13: Edit skill modal reflects the lock
  // **Validates: Requirements 14.1, 14.2, 14.7, 14.10**
  it('reflects the lock and the selected level', () => {
    fc.assert(
      fc.property(entryArb, levelArb, (skill, target) => {
        try {
          renderModal(skill);
          const radios = skillLevels.map((l) => radioFor(l.value));

          expect(radioFor(skill.skill_level).checked).toBe(true);
          expect(radios.filter((r) => r.checked)).toHaveLength(1);

          if (skill.locked) {
            radios.forEach((r) => expect(r).toBeDisabled());
            expect(screen.queryByRole('button', { name: /^Save/ })).toBeNull();
            expect(screen.queryByRole('button', { name: /remove/i })).toBeNull();
            expect(screen.getByText(LOCKED_SKILL_MESSAGE)).toBeInTheDocument();
          } else {
            radios.forEach((r) => expect(r).toBeEnabled());
            expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
            fireEvent.click(radioFor(target));
            expect(radioFor(target).checked).toBe(true);
            const save = screen.getByRole('button', { name: 'Save' });
            if (target !== skill.skill_level) expect(save).toBeEnabled();
            else expect(save).toBeDisabled();
            expect(screen.queryByText(LOCKED_SKILL_MESSAGE)).toBeNull();
          }
        } finally {
          cleanup();
        }
      }),
      { numRuns: 100 },
    );
  });
});
