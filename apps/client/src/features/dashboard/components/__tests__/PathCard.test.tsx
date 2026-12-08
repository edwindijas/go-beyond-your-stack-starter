import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { makePath } from '../../schemas/__tests__/testdata/dashboardFixtures';
import { PathCard } from '../PathCard';
import { renderAtRoot } from './renderWithProviders';

const inProgress = makePath(7, {
  status: 'in_progress',
  completed_tasks: 1,
  total_tasks: 4,
  progress_percentage: 25,
  last_activity_at: new Date().toISOString(),
  next_task_id: 71,
});

describe('PathCard', () => {
  it('shows name, subject, description, progress, last activity and status', () => {
    renderAtRoot(<PathCard path={inProgress} showTasksButton />);
    expect(screen.getByRole('heading', { name: 'Skill 7' })).toBeInTheDocument();
    expect(screen.getByText('language')).toBeInTheDocument();
    expect(screen.getByText('Learn Skill 7 through 4 tasks.')).toBeInTheDocument();
    expect(screen.getByText('1 of 4 tasks')).toBeInTheDocument();
    expect(screen.getByText('25%')).toBeInTheDocument();
    expect(screen.getByRole('progressbar', { name: 'Skill 7 progress' })).toHaveAttribute(
      'aria-valuenow',
      '25',
    );
    expect(screen.getByText('Last activity: Today')).toBeInTheDocument();
    expect(screen.getByText('In Progress')).toBeInTheDocument();
  });

  it.each([
    ['not_started', 'Not Started'],
    ['completed', 'Completed'],
  ] as const)('labels the %s status', (status, label) => {
    renderAtRoot(<PathCard path={makePath(1, { status })} showTasksButton={false} />);
    expect(screen.getByText(label)).toBeInTheDocument();
  });

  it('opens the path overview when the card body is clicked', async () => {
    renderAtRoot(<PathCard path={inProgress} showTasksButton />);
    await userEvent.click(screen.getByText('Learn Skill 7 through 4 tasks.'));
    expect(screen.getByTestId('location')).toHaveTextContent('/learning-path/user/7');
  });

  it('opens the path overview from the title link', async () => {
    renderAtRoot(<PathCard path={inProgress} showTasksButton />);
    await userEvent.click(screen.getByRole('link', { name: 'Skill 7' }));
    expect(screen.getByTestId('location')).toHaveTextContent(/^\/learning-path\/user\/7$/);
  });

  it('opens the next task of that path with Go to Tasks, not the path overview', async () => {
    renderAtRoot(<PathCard path={inProgress} showTasksButton />);
    await userEvent.click(screen.getByRole('button', { name: 'Go to Tasks' }));
    expect(screen.getByTestId('location')).toHaveTextContent(
      /^\/learning-path\/user\/7\/task\/71$/,
    );
  });

  it('does not offer Go to Tasks on a completed path, which can still be revisited', async () => {
    renderAtRoot(
      <PathCard
        path={makePath(3, { status: 'completed', progress_percentage: 100, next_task_id: null })}
        showTasksButton={false}
      />,
    );
    expect(screen.queryByRole('button', { name: 'Go to Tasks' })).not.toBeInTheDocument();
    expect(screen.getByText('100%')).toBeInTheDocument();
    await userEvent.click(screen.getByText('Learn Skill 3 through 4 tasks.'));
    expect(screen.getByTestId('location')).toHaveTextContent('/learning-path/user/3');
  });

  it('shows 0% and no activity for a path that was not started', () => {
    renderAtRoot(<PathCard path={makePath(1)} showTasksButton />);
    expect(screen.getByText('0%')).toBeInTheDocument();
    expect(screen.getByText('0 of 4 tasks')).toBeInTheDocument();
    expect(screen.getByText('Last activity: No activity yet')).toBeInTheDocument();
  });
});
