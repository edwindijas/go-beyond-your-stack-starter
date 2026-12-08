import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { makeStreak } from '../../schemas/__tests__/testdata/dashboardFixtures';
import { StreakCard, streakMessage } from '../StreakCard';
import { renderAtRoot } from './renderWithProviders';

describe('StreakCard', () => {
  it('shows an inactive zero state when there is no activity', () => {
    renderAtRoot(<StreakCard streak={makeStreak()} />);
    expect(screen.getByTestId('current-streak')).toHaveTextContent('0');
    expect(screen.getByTestId('longest-streak')).toHaveTextContent('0');
    expect(screen.getByText('Complete your first task to start a learning streak.')).toBeVisible();
    const week = screen.getByRole('list', { name: 'Weekly learning activity' });
    expect(within(week).getAllByRole('listitem')).toHaveLength(7);
    expect(within(week).queryByLabelText(/: learned$/)).not.toBeInTheDocument();
  });

  it('shows current and longest streak and the active days of the week', () => {
    const base = makeStreak();
    renderAtRoot(
      <StreakCard
        streak={{
          ...base,
          current: 2,
          longest: 5,
          active_today: true,
          week: base.week.map((d) => ({
            ...d,
            active: d.date <= '2026-05-13' && d.date >= '2026-05-12',
          })),
        }}
      />,
    );
    expect(screen.getByTestId('current-streak')).toHaveTextContent('2');
    expect(screen.getByTestId('longest-streak')).toHaveTextContent('5');
    expect(screen.getByLabelText('Tue: learned')).toBeInTheDocument();
    expect(screen.getByLabelText('Wed: learned')).toHaveAttribute('aria-current', 'date');
    expect(screen.getByLabelText('Mon: no learning')).toBeInTheDocument();
  });
});

describe('streakMessage', () => {
  it('covers first day, kept alive, at risk, broken and none', () => {
    const s = makeStreak;
    expect(streakMessage(s({ current: 1, longest: 1, active_today: true }))).toMatch(
      /learned today/,
    );
    expect(streakMessage(s({ current: 3, longest: 3 }))).toMatch(/keep your streak alive/);
    expect(streakMessage(s({ current: 0, longest: 3 }))).toMatch(/has ended/);
    expect(streakMessage(s())).toMatch(/first task/);
  });
});
