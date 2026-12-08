import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { theme } from '@/theme';
import { profileApi } from '../../api/profileApi';
import type { Profile } from '../../schemas/profileSchemas';
import { PersonalInformation } from '../PersonalInformation';

vi.mock('../../api/profileApi', () => ({
  profileApi: {
    getProfile: vi.fn(),
    updateProfile: vi.fn(),
    listAvailableSkills: vi.fn(),
    addSkill: vi.fn(),
    updateSkill: vi.fn(),
    removeSkill: vi.fn(),
  },
}));

const api = vi.mocked(profileApi);

const profile = {
  first_name: 'Ada',
  last_name: 'Lovelace',
  email: 'ada@example.com',
  username: 'ada' as string | null,
};

const renderInfo = (p = profile, onSuccess = vi.fn()) => {
  render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { mutations: { retry: false } } })}
      >
        <PersonalInformation profile={p} onSuccess={onSuccess} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
  return onSuccess;
};

const startEditing = async () => userEvent.click(screen.getByRole('button', { name: 'Edit' }));

beforeEach(() => {
  vi.resetAllMocks();
});

describe('PersonalInformation', () => {
  it('shows the four fields read-only, with Not set for a missing username', () => {
    renderInfo({ ...profile, username: null });
    for (const text of [
      'First Name',
      'Ada',
      'Last Name',
      'Lovelace',
      'Email Address',
      'ada@example.com',
      'Username',
      'Not set',
    ]) {
      expect(screen.getByText(text)).toBeInTheDocument();
    }
    expect(screen.queryByRole('textbox')).toBeNull();
  });

  it('opens the form from Edit and discards input on Cancel', async () => {
    renderInfo();
    await startEditing();
    await userEvent.type(screen.getByLabelText('First Name'), 'X');
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }));
    expect(screen.queryByRole('textbox')).toBeNull();
    await startEditing();
    expect(screen.getByLabelText('First Name')).toHaveValue('Ada');
  });

  it('keeps the email read-only', async () => {
    renderInfo();
    await startEditing();
    expect(screen.getByLabelText('Email Address')).toHaveAttribute('readonly');
  });

  it('requires first and last name without calling the API', async () => {
    renderInfo();
    await startEditing();
    await userEvent.clear(screen.getByLabelText('First Name'));
    await userEvent.clear(screen.getByLabelText('Last Name'));
    await userEvent.click(screen.getByRole('button', { name: 'Save changes' }));
    expect(screen.getByText('First name is required')).toBeInTheDocument();
    expect(screen.getByText('Last name is required')).toBeInTheDocument();
    expect(api.updateProfile).not.toHaveBeenCalled();
  });

  it('rejects an invalid username', async () => {
    renderInfo();
    await startEditing();
    const username = screen.getByLabelText('Username');
    await userEvent.clear(username);
    await userEvent.type(username, 'a b');
    await userEvent.click(screen.getByRole('button', { name: 'Save changes' }));
    expect(screen.getByText(/Use 3 to 100 letters/)).toBeInTheDocument();
    expect(api.updateProfile).not.toHaveBeenCalled();
  });

  it('saves trimmed values, shows a saving state, then announces success', async () => {
    let resolve: (p: Profile) => void = () => {};
    api.updateProfile.mockReturnValue(new Promise((r) => (resolve = r)));
    const onSuccess = renderInfo();
    await startEditing();
    const first = screen.getByLabelText('First Name');
    await userEvent.clear(first);
    await userEvent.type(first, '  Grace ');
    await userEvent.click(screen.getByRole('button', { name: 'Save changes' }));
    expect(screen.getByRole('button', { name: 'Saving…' })).toBeDisabled();
    expect(api.updateProfile.mock.calls[0][0]).toEqual({
      first_name: 'Grace',
      last_name: 'Lovelace',
      username: 'ada',
    });
    resolve({ ...profile, first_name: 'Grace', skills: [] });
    await vi.waitFor(() => expect(onSuccess).toHaveBeenCalledWith('Profile updated.'));
    expect(screen.queryByRole('textbox')).toBeNull();
  });

  it('shows a taken username on the username field', async () => {
    api.updateProfile.mockRejectedValue(new ApiError('Username already taken', 409));
    renderInfo();
    await startEditing();
    await userEvent.click(screen.getByRole('button', { name: 'Save changes' }));
    expect(await screen.findByText('Username already taken')).toBeInTheDocument();
    expect(screen.getByLabelText('Username')).toHaveAttribute('aria-invalid', 'true');
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('shows other errors in an alert and stays in edit mode', async () => {
    api.updateProfile.mockRejectedValue(new ApiError('Internal server error', 500));
    renderInfo();
    await startEditing();
    await userEvent.click(screen.getByRole('button', { name: 'Save changes' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('Internal server error');
    expect(screen.getByLabelText('First Name')).toBeInTheDocument();
  });
});
