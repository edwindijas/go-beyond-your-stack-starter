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
  it('shows the My Skills heading and description', () => {
    renderSection([]);
    expect(screen.getByRole('heading', { name: 'My Skills' })).toBeInTheDocument();
    expect(
      screen.getByText(
        'Manage the technologies, programming languages, and skills associated with your profile.',
      ),
    ).toBeInTheDocument();
  });

  it('lists cards in order with category, level and Locked only when locked', () => {
    renderSection([entry('1', 'Go', 'advanced', true), entry('2', 'React', 'basic')]);
    const cards = screen.getAllByRole('listitem');
    expect(cards).toHaveLength(2);
    expect(within(cards[0]).getByText('Go')).toBeInTheDocument();
    expect(within(cards[0]).getByText('Language · Advanced · Locked')).toBeInTheDocument();
    expect(within(cards[1]).getByText('React')).toBeInTheDocument();
    expect(within(cards[1]).getByText('Language · Basic')).toBeInTheDocument();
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
    expect(screen.getByText(/You have not added any skills yet/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Add Skill' })).toBeInTheDocument();
  });
});
