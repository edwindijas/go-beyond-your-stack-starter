import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { LearningProgress } from '../LearningProgress';

const progress = {
  total_tasks: 4,
  completed_tasks: 1,
  remaining_tasks: 3,
  progress_percentage: 25,
  last_activity_at: null,
};

const wrap = (ui: React.ReactElement) => render(<ThemeProvider theme={theme}>{ui}</ThemeProvider>);

describe('LearningProgress', () => {
  it('shows the server values and stage', () => {
    wrap(<LearningProgress progress={progress} stage="basic" />);
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '25');
    expect(screen.getByText('Completed: 1 concepts')).toBeInTheDocument();
    expect(screen.getByText('Remaining: 3 concepts')).toBeInTheDocument();
    expect(screen.getByText('Stage: Foundational')).toBeInTheDocument();
    expect(screen.queryByText(/Last activity/)).not.toBeInTheDocument();
  });

  it('shows last activity when present', () => {
    wrap(
      <LearningProgress
        progress={{ ...progress, last_activity_at: '2025-01-02T10:00:00Z' }}
        stage="completed"
      />,
    );
    expect(screen.getByText(/Last activity:/)).toBeInTheDocument();
  });
});
