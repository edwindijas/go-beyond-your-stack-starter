import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { TaskStatusBadge } from '../TaskStatusBadge';

describe('TaskStatusBadge', () => {
  it.each([
    ['current', 'Current'],
    ['completed', 'Completed'],
    ['upcoming', 'Upcoming'],
  ] as const)('renders %s as %s', (status, label) => {
    render(
      <ThemeProvider theme={theme}>
        <TaskStatusBadge status={status} />
      </ThemeProvider>,
    );
    expect(screen.getByText(label)).toHaveAttribute('data-status', status);
  });
});
