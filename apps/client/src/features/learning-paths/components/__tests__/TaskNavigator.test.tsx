import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { TaskNavigator, type TaskNavigatorProps } from '../TaskNavigator';

const props: TaskNavigatorProps = {
  userPathId: 3,
  previous: { id: 11, title: 'Practise: Stacks', access: 'completed' },
  next: { id: 13, title: 'Practise: Heaps', access: 'current' },
  position: { index: 3, total: 12 },
};

const renderNav = (over: Partial<TaskNavigatorProps> = {}) =>
  render(
    <ThemeProvider theme={theme}>
      <MemoryRouter>
        <TaskNavigator {...props} {...over} />
      </MemoryRouter>
    </ThemeProvider>,
  );

describe('TaskNavigator', () => {
  it('shows previous and next links and the position', () => {
    renderNav();
    expect(screen.getByRole('link', { name: 'Practise: Stacks' })).toHaveAttribute(
      'href',
      '/learning-path/user/3/task/11',
    );
    expect(screen.getByRole('link', { name: 'Practise: Heaps' })).toHaveAttribute(
      'href',
      '/learning-path/user/3/task/13',
    );
    expect(screen.getByText('Task 3 of 12')).toBeInTheDocument();
  });

  it('marks the current task with an accessible label', () => {
    renderNav();
    expect(screen.getByLabelText('Current task: task 3 of 12')).toBeInTheDocument();
  });

  it('shows a locked indicator and no link for a locked next task', () => {
    renderNav({ next: { id: 13, title: null, access: 'locked' } });
    expect(screen.getByText(/Locked/)).toBeInTheDocument();
    expect(screen.getAllByRole('link')).toHaveLength(1);
    expect(screen.queryByRole('link', { name: /next/i })).not.toBeInTheDocument();
  });

  it('omits the previous task on the first task', () => {
    renderNav({ previous: null, position: { index: 1, total: 12 } });
    expect(screen.queryByText('Previous')).not.toBeInTheDocument();
    expect(screen.getByText('Next')).toBeInTheDocument();
  });

  it('omits the next task on the last task', () => {
    renderNav({ next: null, position: { index: 12, total: 12 } });
    expect(screen.queryByText('Next')).not.toBeInTheDocument();
    expect(screen.getByText('Previous')).toBeInTheDocument();
  });

  it('shows no percentages, counts or progress bars', () => {
    renderNav();
    expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
    expect(screen.queryByText(/%|remaining|completed \d/i)).not.toBeInTheDocument();
  });
});
