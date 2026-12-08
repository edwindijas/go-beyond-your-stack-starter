import { fireEvent, render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { CompletedTasks } from '../CompletedTasks';
import { CurrentTaskCard } from '../CurrentTaskCard';
import { LearningPathTimeline } from '../LearningPathTimeline';
import { TaskNavigation } from '../TaskNavigation';
import { TaskProgressSummary } from '../TaskProgressSummary';
import { UpcomingTasks } from '../UpcomingTasks';
import { makeProgress, makeTask } from './testdata/tasks';

const wrap = (ui: React.ReactElement) => render(<ThemeProvider theme={theme}>{ui}</ThemeProvider>);

describe('TaskProgressSummary', () => {
  it('shows name, counts and last activity', () => {
    wrap(<TaskProgressSummary pathName="Go" progress={makeProgress()} />);
    expect(screen.getByRole('heading', { name: 'Go' })).toBeInTheDocument();
    expect(screen.getByText('25%')).toBeInTheDocument();
    expect(screen.getByText('Last activity: 2026-03-02')).toBeInTheDocument();
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });

  it('shows the completed state', () => {
    wrap(
      <TaskProgressSummary
        pathName="Go"
        progress={makeProgress({
          completed_tasks: 4,
          remaining_tasks: 0,
          progress_percentage: 100,
        })}
      />,
    );
    expect(screen.getByRole('status')).toHaveTextContent('All tasks completed');
  });

  it('shows the empty state', () => {
    wrap(
      <TaskProgressSummary
        pathName="Go"
        progress={makeProgress({
          total_tasks: 0,
          completed_tasks: 0,
          remaining_tasks: 0,
          progress_percentage: 0,
          last_activity_at: null,
        })}
      />,
    );
    expect(screen.getByText('This path has no tasks yet.')).toBeInTheDocument();
    expect(screen.queryByText(/Last activity/)).not.toBeInTheDocument();
  });
});

describe('CurrentTaskCard', () => {
  const task = makeTask(2, { status: 'current' });

  it('labels the action Start Task without completed tasks', () => {
    const onAction = vi.fn();
    wrap(<CurrentTaskCard task={task} hasCompletedTasks={false} onAction={onAction} />);
    fireEvent.click(screen.getByRole('button', { name: 'Start Task' }));
    expect(onAction).toHaveBeenCalledWith(2);
    expect(screen.getByText('Expected outcome: Outcome 2')).toBeInTheDocument();
    expect(screen.getByText('Current')).toBeInTheDocument();
  });

  it('labels the action Continue Task with completed tasks', () => {
    wrap(<CurrentTaskCard task={task} hasCompletedTasks />);
    expect(screen.getByRole('button', { name: 'Continue Task' })).toBeInTheDocument();
  });

  it('falls back to the concept level when the task definition is missing', () => {
    wrap(<CurrentTaskCard task={{ ...task, task: null }} hasCompletedTasks={false} />);
    expect(screen.getByText('basic')).toBeInTheDocument();
    expect(screen.queryByText(/Expected outcome/)).not.toBeInTheDocument();
  });
});

describe('UpcomingTasks', () => {
  it('lists tasks with position and selects one', () => {
    const onSelect = vi.fn();
    wrap(<UpcomingTasks tasks={[makeTask(3), makeTask(4)]} onSelect={onSelect} />);
    fireEvent.click(screen.getByRole('button', { name: /3\. Concept 3/ }));
    expect(onSelect).toHaveBeenCalledWith(3);
    expect(screen.getAllByText(/Upcoming$/).length).toBeGreaterThan(0);
  });

  it('shows an empty state', () => {
    wrap(<UpcomingTasks tasks={[]} />);
    expect(screen.getByText('No upcoming tasks.')).toBeInTheDocument();
  });
});

describe('CompletedTasks', () => {
  it('lists completed tasks with date and review action', () => {
    const onSelect = vi.fn();
    const done = makeTask(1, {
      status: 'completed',
      completed: true,
      completed_at: '2026-03-01T09:00:00Z',
    });
    wrap(<CompletedTasks tasks={[done, makeTask(2, { completed: true })]} onSelect={onSelect} />);
    expect(screen.getByText('Completed on 2026-03-01')).toBeInTheDocument();
    expect(screen.getAllByText('Completed')).toHaveLength(2);
    fireEvent.click(screen.getByRole('button', { name: 'Review Concept 1' }));
    expect(onSelect).toHaveBeenCalledWith(1);
  });

  it('shows an empty state', () => {
    wrap(<CompletedTasks tasks={[]} />);
    expect(screen.getByText('No completed tasks yet.')).toBeInTheDocument();
  });
});

describe('LearningPathTimeline', () => {
  it('shows groups with completion indicators', () => {
    wrap(
      <LearningPathTimeline
        structure={[
          {
            category: 'Syntax',
            level: 'basic',
            total: 2,
            completed: 2,
            concepts: [
              { id: 1, name: 'Variables', completed: true },
              { id: 2, name: 'Loops', completed: true },
            ],
          },
          {
            category: 'Concurrency',
            level: 'intermediate',
            total: 1,
            completed: 0,
            concepts: [{ id: 3, name: 'Channels', completed: false }],
          },
        ]}
      />,
    );
    expect(screen.getByText('✓ 2/2')).toBeInTheDocument();
    expect(screen.getByText('0/1')).toBeInTheDocument();
    expect(screen.getByText(/Variables \(completed\)/)).toBeInTheDocument();
    expect(screen.getByText('Channels')).toBeInTheDocument();
  });

  it('shows an empty state', () => {
    wrap(<LearningPathTimeline structure={[]} />);
    expect(screen.getByText('No concepts in this path.')).toBeInTheDocument();
  });
});

describe('TaskNavigation', () => {
  it('navigates to previous and next tasks', () => {
    const onNavigate = vi.fn();
    wrap(
      <TaskNavigation
        previousTaskId={1}
        nextTaskId={3}
        currentLabel="Goroutines"
        onNavigate={onNavigate}
      />,
    );
    fireEvent.click(screen.getByRole('button', { name: 'Previous' }));
    fireEvent.click(screen.getByRole('button', { name: 'Next' }));
    expect(onNavigate.mock.calls).toEqual([[1], [3]]);
    expect(screen.getByText('Goroutines')).toBeInTheDocument();
  });

  it('disables missing controls', () => {
    const onNavigate = vi.fn();
    wrap(
      <TaskNavigation
        previousTaskId={null}
        nextTaskId={null}
        currentLabel="Only"
        onNavigate={onNavigate}
      />,
    );
    expect(screen.getByRole('button', { name: 'Previous' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled();
  });
});
