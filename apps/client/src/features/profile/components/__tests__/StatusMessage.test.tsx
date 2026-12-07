import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';

import { theme } from '@/theme';
import { StatusMessage } from '../StatusMessage';

const renderMessage = (variant: 'success' | 'error') =>
  render(
    <ThemeProvider theme={theme}>
      <StatusMessage variant={variant} message="Hello" />
    </ThemeProvider>,
  );

describe('StatusMessage', () => {
  it('uses role="status" for success', () => {
    renderMessage('success');
    expect(screen.getByRole('status')).toHaveTextContent('Hello');
  });

  it('uses role="alert" for errors', () => {
    renderMessage('error');
    expect(screen.getByRole('alert')).toHaveTextContent('Hello');
  });
});
