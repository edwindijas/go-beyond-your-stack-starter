import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { TextField } from '../TextField';
import type { TextFieldProps } from '../TextField';

const renderField = (props: Partial<TextFieldProps> = {}) =>
  render(
    <ThemeProvider theme={theme}>
      <TextField label="Username" {...props} />
    </ThemeProvider>,
  );

describe('TextField', () => {
  it('associates the label with the input', async () => {
    const onChange = vi.fn();
    renderField({ onChange });
    await userEvent.type(screen.getByLabelText('Username'), 'ab');
    expect(onChange).toHaveBeenCalledTimes(2);
  });

  it('shows the hint when there is no error', () => {
    renderField({ hint: 'Three or more characters' });
    const input = screen.getByLabelText('Username');
    expect(input).not.toHaveAttribute('aria-invalid');
    expect(input).toHaveAccessibleDescription('Three or more characters');
  });

  it('marks the input invalid and describes it by the error', () => {
    renderField({ hint: 'A hint', error: 'Too short' });
    const input = screen.getByLabelText('Username');
    expect(input).toHaveAttribute('aria-invalid', 'true');
    expect(input).toHaveAccessibleDescription('Too short');
    expect(screen.queryByText('A hint')).toBeNull();
  });

  it('renders the end adornment', () => {
    renderField({ endAdornment: <button type="button">Show</button> });
    expect(screen.getByRole('button', { name: 'Show' })).toBeInTheDocument();
  });
});
