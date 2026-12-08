import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { HintsPanel } from '../HintsPanel';

const renderPanel = (hints: string[]) =>
  render(
    <ThemeProvider theme={theme}>
      <HintsPanel hints={hints} />
    </ThemeProvider>,
  );

describe('HintsPanel', () => {
  it('renders nothing without hints', () => {
    const { container } = renderPanel([]);
    expect(container).toBeEmptyDOMElement();
  });

  it('hides all hint text at first', () => {
    renderPanel(['one', 'two']);
    expect(screen.queryByText('one')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Hint 1' })).toHaveAttribute(
      'aria-expanded',
      'false',
    );
  });

  it('reveals only the chosen hint', async () => {
    renderPanel(['one', 'two']);
    await userEvent.click(screen.getByRole('button', { name: 'Hint 2' }));
    expect(screen.getByText('two')).toBeInTheDocument();
    expect(screen.queryByText('one')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Hint 2' })).toHaveAttribute('aria-expanded', 'true');
  });

  it('reveals every hint with Show all hints', async () => {
    renderPanel(['<i>one</i>', 'two']);
    await userEvent.click(screen.getByRole('button', { name: 'Show all hints' }));
    expect(screen.getByText('<i>one</i>')).toBeInTheDocument();
    expect(screen.getByText('two')).toBeInTheDocument();
  });
});
