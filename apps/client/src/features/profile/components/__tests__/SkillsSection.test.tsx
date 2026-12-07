import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { vi } from 'vitest';
import { theme } from '@/theme';
import type { UserSkillEntry } from '../../schemas/profileSchemas';
import { SkillsSection } from '../SkillsSection';

const entry = (id: string, name: string, level: UserSkillEntry['skill_level'], locked = false) => ({
  id: `uuid-${id}`,
  skill: { id: Number(id), name, type: 'language' },
  skill_level: level,
  locked,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
});

const renderSection = (skills: UserSkillEntry[], onAdd = vi.fn(), onEdit = vi.fn()) => {
  const view = render(
    <ThemeProvider theme={theme}>
      <SkillsSection skills={skills} onAdd={onAdd} onEdit={onEdit} />
    </ThemeProvider>,
  );
  return { ...view, onAdd, onEdit };
};

describe('SkillsSection', () => {
  it('lists rows in order with level labels and a Locked badge only when locked', () => {
    renderSection([entry('1', 'Go', 'advanced', true), entry('2', 'React', 'basic')]);
    const rows = screen.getAllByRole('listitem');
    expect(rows).toHaveLength(2);
    expect(within(rows[0]).getByText('Go')).toBeInTheDocument();
    expect(within(rows[0]).getByText('Advanced')).toBeInTheDocument();
    expect(within(rows[0]).getByText('Locked')).toBeInTheDocument();
    expect(within(rows[1]).getByText('React')).toBeInTheDocument();
    expect(within(rows[1]).getByText('Basic')).toBeInTheDocument();
    expect(within(rows[1]).queryByText('Locked')).not.toBeInTheDocument();
  });

  it('does not show database ids and contains no inputs', () => {
    const { container } = renderSection([entry('1', 'Go', 'basic')]);
    expect(container).not.toHaveTextContent('uuid-1');
    expect(container.querySelector('input, select, textarea')).toBeNull();
  });

  it('calls onAdd and onEdit with the skill', async () => {
    const skill = entry('1', 'Go', 'basic');
    const { onAdd, onEdit } = renderSection([skill]);
    await userEvent.click(screen.getByRole('button', { name: 'Add Skill' }));
    await userEvent.click(screen.getByRole('button', { name: 'Edit Go' }));
    expect(onAdd).toHaveBeenCalledOnce();
    expect(onEdit).toHaveBeenCalledWith(skill);
  });

  it('shows an empty state explaining how to add a skill', () => {
    renderSection([]);
    expect(screen.queryByRole('list')).not.toBeInTheDocument();
    expect(screen.getByText(/Add Skill to pick a skill/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Add Skill' })).toBeInTheDocument();
  });
});
