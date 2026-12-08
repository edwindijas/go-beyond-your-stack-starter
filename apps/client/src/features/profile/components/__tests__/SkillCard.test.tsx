import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import type { UserSkillEntry } from '../../schemas/profileSchemas';
import { SkillCard } from '../SkillCard';

const skill: UserSkillEntry = {
  id: 'u1',
  skill: { id: 1, name: 'Docker', type: 'tool' },
  skill_level: 'intermediate',
  locked: false,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
};

const renderCard = (entry = skill, onEdit = vi.fn()) => {
  render(
    <ThemeProvider theme={theme}>
      <ul>
        <SkillCard skill={entry} onEdit={onEdit} />
      </ul>
    </ThemeProvider>,
  );
  return onEdit;
};

describe('SkillCard', () => {
  it('shows the name, category and level', () => {
    renderCard();
    expect(screen.getByText('Docker')).toBeInTheDocument();
    expect(screen.getByText('Tool · Intermediate')).toBeInTheDocument();
  });

  it('marks a locked skill', () => {
    renderCard({ ...skill, locked: true });
    expect(screen.getByText('Tool · Intermediate · Locked')).toBeInTheDocument();
  });

  it('calls onEdit with the skill from the edit button', async () => {
    const onEdit = renderCard();
    await userEvent.click(screen.getByRole('button', { name: 'Edit Docker' }));
    expect(onEdit).toHaveBeenCalledWith(skill);
  });
});
