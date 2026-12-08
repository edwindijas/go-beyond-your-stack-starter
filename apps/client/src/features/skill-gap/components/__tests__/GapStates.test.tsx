import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { GapStates, type GapStatesProps } from '../GapStates';

const renderState = (props: GapStatesProps) =>
  render(
    <ThemeProvider theme={theme}>
      <GapStates {...props} />
    </ThemeProvider>,
  );

describe('GapStates', () => {
  it('shows the loading state', () => {
    renderState({ state: 'loading' });
    expect(screen.getByRole('status')).toHaveTextContent(/analysing/i);
  });

  it('shows the error with a working retry action', async () => {
    const onRetry = vi.fn();
    renderState({ state: 'error', onRetry });
    expect(screen.getByRole('alert')).toHaveTextContent(/could not load/i);
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it('shows the empty state', () => {
    renderState({ state: 'empty' });
    expect(screen.getByText(/no concepts/i)).toBeInTheDocument();
  });

  it('shows the no target state', () => {
    renderState({ state: 'no-target' });
    expect(screen.getByText(/select a target skill/i)).toBeInTheDocument();
  });
});
