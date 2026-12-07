import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { DashboardPage } from '../DashboardPage';

describe('DashboardPage', () => {
  it('renders the Overview heading and Hello World!', () => {
    render(
      <ThemeProvider theme={theme}>
        <DashboardPage />
      </ThemeProvider>,
    );
    expect(screen.getByRole('heading', { level: 1, name: 'Overview' })).toBeInTheDocument();
    expect(screen.getByText('Hello World!')).toBeInTheDocument();
  });
});
