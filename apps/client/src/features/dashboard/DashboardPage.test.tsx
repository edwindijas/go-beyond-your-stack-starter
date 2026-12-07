import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { theme } from '@/theme';
import { DashboardPage } from './pages/DashboardPage';

describe('DashboardPage', () => {
  it('shows Hello world', () => {
    render(
      <ThemeProvider theme={theme}>
        <DashboardPage />
      </ThemeProvider>,
    );
    expect(screen.getByRole('heading', { name: 'Hello world' })).toBeInTheDocument();
  });
});
