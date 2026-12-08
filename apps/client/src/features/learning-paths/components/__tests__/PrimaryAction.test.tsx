import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { PrimaryAction, type PrimaryActionProps } from '../PrimaryAction';

const setup = (props: Partial<PrimaryActionProps> & Pick<PrimaryActionProps, 'action'>) => {
  const onAction = vi.fn();
  const onReview = vi.fn();
  render(
    <ThemeProvider theme={theme}>
      <PrimaryAction onAction={onAction} onReview={onReview} {...props} />
    </ThemeProvider>,
  );
  return { onAction, onReview };
};

describe('PrimaryAction', () => {
  it('shows Start Learning and calls onAction', async () => {
    const { onAction } = setup({ action: 'start' });
    await userEvent.click(screen.getByRole('button', { name: 'Start Learning' }));
    expect(onAction).toHaveBeenCalledTimes(1);
  });

  it('disables the button while pending', async () => {
    const { onAction } = setup({ action: 'start', pending: true });
    const button = screen.getByRole('button', { name: 'Start Learning' });
    expect(button).toBeDisabled();
    await userEvent.click(button);
    expect(onAction).not.toHaveBeenCalled();
  });

  it('shows Continue Learning', () => {
    setup({ action: 'continue' });
    expect(screen.getByRole('button', { name: 'Continue Learning' })).toBeEnabled();
  });

  it('shows the completed state with a review action', async () => {
    const { onReview, onAction } = setup({ action: 'completed' });
    expect(screen.getByText('Learning Completed')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Learning$/ })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Review completed concepts' }));
    expect(onReview).toHaveBeenCalledTimes(1);
    expect(onAction).not.toHaveBeenCalled();
  });
});
