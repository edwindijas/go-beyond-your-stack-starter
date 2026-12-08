import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import {
  activeDashboard,
  allDoneDashboard,
  emptyDashboard,
  notStartedDashboard,
} from '../../schemas/__tests__/testdata/dashboardFixtures';
import { DashboardView } from '../DashboardView';
import { renderAtRoot } from './renderWithProviders';

const stat = (label: string) => screen.getByText(label).previousElementSibling;

describe('DashboardView, State A: no learning paths', () => {
  it('shows the empty state with the call to action and a zero streak, but no statistics', () => {
    renderAtRoot(<DashboardView dashboard={emptyDashboard} name="Ada" />);
    expect(
      screen.getByRole('heading', { name: 'Your learning journey starts here.' }),
    ).toBeVisible();
    expect(screen.getByText(/create learning paths based on the skills you have/i)).toBeVisible();
    expect(screen.getByRole('link', { name: 'Explore Learning Paths' })).toHaveAttribute(
      'href',
      '/learning-paths',
    );
    expect(screen.getByTestId('current-streak')).toHaveTextContent('0');
    expect(screen.queryByLabelText('Learning statistics')).not.toBeInTheDocument();
    expect(screen.queryByText('Active learning paths')).not.toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Welcome back, Ada' })).toBeVisible();
  });

  it('navigates to the learning paths page', async () => {
    renderAtRoot(<DashboardView dashboard={emptyDashboard} />);
    await userEvent.click(screen.getByRole('link', { name: 'Explore Learning Paths' }));
    expect(screen.getByTestId('location')).toHaveTextContent(/^\/learning-paths$/);
  });
});

describe('DashboardView, State B: paths but no completed tasks', () => {
  it('shows paths at 0%, zero completed tasks, encouragement and Go to Tasks', () => {
    renderAtRoot(<DashboardView dashboard={notStartedDashboard} />);
    expect(stat('Completed Tasks')).toHaveTextContent('0');
    expect(stat('Remaining Tasks')).toHaveTextContent('8');
    expect(screen.getAllByText('0%')).toHaveLength(2);
    expect(screen.getAllByText('Not Started')).toHaveLength(2);
    expect(screen.getByText(/not completed a task yet/i)).toBeVisible();
    expect(screen.getAllByRole('button', { name: 'Go to Tasks' })).toHaveLength(2);
  });
});

describe('DashboardView, State C: learning in progress', () => {
  it('shows statistics from the server numbers', () => {
    renderAtRoot(<DashboardView dashboard={activeDashboard} />);
    expect(stat('Active Learning Paths')).toHaveTextContent('1');
    expect(stat('Completed Tasks')).toHaveTextContent('6');
    expect(stat('Remaining Tasks')).toHaveTextContent('2');
    expect(stat('Completed Learning Paths')).toHaveTextContent('1');
  });

  it('shows the streak and the weekly activity', () => {
    renderAtRoot(<DashboardView dashboard={activeDashboard} />);
    expect(screen.getByTestId('current-streak')).toHaveTextContent('2');
    expect(screen.getByTestId('longest-streak')).toHaveTextContent('3');
    expect(screen.getAllByLabelText(/: learned$/)).toHaveLength(2);
  });

  it('lists active and completed paths in separate sections', () => {
    renderAtRoot(<DashboardView dashboard={activeDashboard} />);
    const active = screen.getByRole('region', { name: 'Active learning paths' });
    const done = screen.getByRole('region', { name: 'Completed learning paths' });
    expect(within(active).getByText('Skill 1')).toBeVisible();
    expect(within(active).queryByText('Skill 2')).not.toBeInTheDocument();
    expect(within(done).getByText('Skill 2')).toBeVisible();
    expect(within(done).getByText('100%')).toBeVisible();
    expect(within(done).queryByRole('button', { name: 'Go to Tasks' })).not.toBeInTheDocument();
  });

  it('continues the most recent path at its next task', async () => {
    renderAtRoot(<DashboardView dashboard={activeDashboard} />);
    const region = screen.getByRole('region', { name: 'Continue learning' });
    await userEvent.click(within(region).getByRole('link', { name: 'Resume' }));
    expect(screen.getByTestId('location')).toHaveTextContent(
      /^\/learning-path\/user\/1\/task\/103$/,
    );
  });

  it('goes to the task overview of the clicked path only', async () => {
    renderAtRoot(<DashboardView dashboard={notStartedDashboard} />);
    const second = screen.getByTestId('path-card-2');
    await userEvent.click(within(second).getByRole('button', { name: 'Go to Tasks' }));
    expect(screen.getByTestId('location')).toHaveTextContent(
      /^\/learning-path\/user\/2\/task\/200$/,
    );
  });
});

describe('DashboardView, State D: every path completed', () => {
  it('shows completed statistics, the longest streak and encourages another path', () => {
    renderAtRoot(<DashboardView dashboard={allDoneDashboard} />);
    expect(stat('Active Learning Paths')).toHaveTextContent('0');
    expect(stat('Completed Learning Paths')).toHaveTextContent('1');
    expect(screen.getByTestId('current-streak')).toHaveTextContent('0');
    expect(screen.getByTestId('longest-streak')).toHaveTextContent('4');
    expect(screen.queryByRole('region', { name: 'Active learning paths' })).not.toBeInTheDocument();
    expect(screen.getByRole('region', { name: 'Completed learning paths' })).toBeVisible();
    expect(screen.getByRole('link', { name: 'Explore Learning Paths' })).toHaveAttribute(
      'href',
      '/learning-paths',
    );
  });
});
