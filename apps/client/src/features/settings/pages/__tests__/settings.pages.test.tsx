import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { AccountSettingsPage } from '../AccountSettingsPage';

describe('AccountSettingsPage', () => {
  it('shows the Change Password heading, description and form', () => {
    render(
      <ThemeProvider theme={theme}>
        <QueryClientProvider client={new QueryClient()}>
          <AccountSettingsPage />
        </QueryClientProvider>
      </ThemeProvider>,
    );
    expect(screen.getByRole('heading', { level: 1, name: 'Change Password' })).toBeInTheDocument();
    expect(
      screen.getByText('Update your password to keep your account secure.'),
    ).toBeInTheDocument();
    expect(screen.getByLabelText('Current Password')).toBeInTheDocument();
  });
});
