import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it, vi } from 'vitest';

import { theme } from '@/theme';
import { ProfileDetails } from '../ProfileDetails';

const profile = {
  first_name: 'Ada',
  last_name: 'Lovelace',
  email: 'ada@example.com',
  username: 'ada' as string | null,
};

const renderDetails = (p = profile, onEdit = vi.fn()) => {
  render(
    <ThemeProvider theme={theme}>
      <ProfileDetails profile={p} onEdit={onEdit} />
    </ThemeProvider>,
  );
  return onEdit;
};

describe('ProfileDetails', () => {
  it('shows the four rows as read-only text', () => {
    renderDetails();
    for (const text of [
      'First name',
      'Ada',
      'Last name',
      'Lovelace',
      'Email',
      'ada@example.com',
      'Username',
      'ada',
    ]) {
      expect(screen.getByText(text)).toBeInTheDocument();
    }
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
  });

  it('shows "Not set" when there is no username', () => {
    renderDetails({ ...profile, username: null });
    expect(screen.getByText('Not set')).toBeInTheDocument();
  });

  it('calls onEdit when Edit is activated', async () => {
    const onEdit = renderDetails();
    await userEvent.click(screen.getByRole('button', { name: 'Edit' }));
    expect(onEdit).toHaveBeenCalledOnce();
  });
});
