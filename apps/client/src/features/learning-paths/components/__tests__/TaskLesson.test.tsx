import { fireEvent, render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import type { TaskItem } from '../../schemas/overviewSchemas';
import { TaskLesson } from '../TaskLesson';

const task: TaskItem = {
  id: 2,
  position: 2,
  status: 'current',
  completed: false,
  completed_at: null,
  concept: {
    id: 20,
    name: 'Goroutines',
    description: 'Run functions concurrently.',
    level: 'intermediate',
    category: 'Concurrency',
  },
  task: {
    title: 'Spawn workers',
    difficulty: 'medium',
    estimated_minutes: 30,
    expected_outcome: 'You can start and wait for goroutines.',
    type: 'exercise',
  },
};

const renderLesson = (item: TaskItem, nextTaskId: number | null, onSubmitTask = vi.fn()) =>
  render(
    <MemoryRouter>
      <ThemeProvider theme={theme}>
        <TaskLesson
          task={item}
          userPathId={7}
          nextTaskId={nextTaskId}
          onSubmitTask={onSubmitTask}
        />
      </ThemeProvider>
    </MemoryRouter>,
  );

describe('TaskLesson', () => {
  it('shows the lesson fields and calls onSubmitTask', () => {
    const onSubmit = vi.fn();
    renderLesson(task, 3, onSubmit);
    expect(screen.getByText('Goroutines')).toBeInTheDocument();
    expect(screen.getByText('Run functions concurrently.')).toBeInTheDocument();
    expect(screen.getByText('intermediate')).toBeInTheDocument();
    expect(screen.getByText('Spawn workers')).toBeInTheDocument();
    expect(screen.getByText('medium')).toBeInTheDocument();
    expect(screen.getByText('30 min')).toBeInTheDocument();
    expect(screen.getByText(/You can start and wait/)).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: 'Submit Task' }));
    expect(onSubmit).toHaveBeenCalledTimes(1);
  });

  it('hides the badge and links while the task is open', () => {
    renderLesson(task, 3);
    expect(screen.queryByText('Completed')).not.toBeInTheDocument();
    expect(screen.queryByRole('link')).not.toBeInTheDocument();
  });

  it('shows the badge and a next task link when completed', () => {
    renderLesson({ ...task, completed: true, status: 'completed' }, 3);
    expect(screen.getByText('Completed')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Next task' })).toHaveAttribute(
      'href',
      '/learning-path/user/7/task/3',
    );
  });

  it('links back to the path when completed and no next task exists', () => {
    renderLesson({ ...task, completed: true, status: 'completed' }, null);
    expect(screen.getByRole('link', { name: 'Back to path' })).toHaveAttribute(
      'href',
      '/learning-path/user/7',
    );
  });
});
