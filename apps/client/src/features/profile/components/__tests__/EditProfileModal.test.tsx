import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { theme } from '@/theme';
import { profileApi } from '../../api/profileApi';
import { EditProfileModal } from '../EditProfileModal';

vi.mock('../../api/profileApi', () => ({
  profileApi: { updateProfile: vi.fn() },
}));

const api = vi.mocked(profileApi);

const profile = {
  first_name: 'Ada',
  last_name: 'Lovelace',
  email: 'ada@example.com',
  username: 'ada' as string | null,
};

const renderModal = (open = true) => {
  const onClose = vi.fn();
  const onSuccess = vi.fn();
  const client = new QueryClient({
    defaultOptions: { mutations: { retry: false } },
  });
  const ui = (isOpen: boolean) => (
    <QueryClientProvider client={client}>
      <ThemeProvider theme={theme}>
        <EditProfileModal open={isOpen} profile={profile} onClose={onClose} onSuccess={onSuccess} />
      </ThemeProvider>
    </QueryClientProvider>
  );
  const view = render(ui(open));
  return { onClose, onSuccess, rerender: (o: boolean) => view.rerender(ui(o)) };
};

beforeEach(() => {
  vi.resetAllMocks();
});

describe('EditProfileModal', () => {
  it('renders nothing when closed', () => {
    renderModal(false);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('prefills the inputs and shows email read-only', () => {
    renderModal();
    expect(screen.getByLabelText('First name')).toHaveValue('Ada');
    expect(screen.getByLabelText('Last name')).toHaveValue('Lovelace');
    expect(screen.getByLabelText('Username')).toHaveValue('ada');
    expect(screen.getByText('ada@example.com')).toBeInTheDocument();
    expect(screen.getAllByRole('textbox')).toHaveLength(3);
  });

  it('shows field errors and sends no request when invalid', async () => {
    renderModal();
    await userEvent.clear(screen.getByLabelText('First name'));
    await userEvent.clear(screen.getByLabelText('Username'));
    await userEvent.type(screen.getByLabelText('Username'), 'a!');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(screen.getByText('First name is required')).toBeInTheDocument();
    expect(screen.getByText(/3 to 100 letters/)).toBeInTheDocument();
    expect(api.updateProfile).not.toHaveBeenCalled();
  });

  it('saves trimmed values, then announces and closes', async () => {
    api.updateProfile.mockResolvedValue({ ...profile, skills: [] });
    const { onClose, onSuccess } = renderModal();
    await userEvent.clear(screen.getByLabelText('First name'));
    await userEvent.type(screen.getByLabelText('First name'), '  Grace ');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(onSuccess).toHaveBeenCalledWith('Profile updated.'));
    expect(api.updateProfile.mock.calls[0][0]).toEqual({
      first_name: 'Grace',
      last_name: 'Lovelace',
      username: 'ada',
    });
    expect(onClose).toHaveBeenCalled();
  });

  it('disables Save with a pending label while saving', async () => {
    api.updateProfile.mockReturnValue(new Promise(() => {}));
    renderModal();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    const pending = await screen.findByRole('button', { name: 'Saving…' });
    expect(pending).toBeDisabled();
  });

  it('stays open, keeps input and shows the error on failure', async () => {
    api.updateProfile.mockRejectedValue(new Error('Username already taken'));
    const { onClose, onSuccess } = renderModal();
    await userEvent.clear(screen.getByLabelText('Username'));
    await userEvent.type(screen.getByLabelText('Username'), 'grace');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('Username already taken');
    expect(screen.getByLabelText('Username')).toHaveValue('grace');
    expect(onClose).not.toHaveBeenCalled();
    expect(onSuccess).not.toHaveBeenCalled();
  });

  it('closes on Cancel and Escape, and reopens with saved values', async () => {
    const { onClose, rerender } = renderModal();
    await userEvent.type(screen.getByLabelText('First name'), 'zzz');
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }));
    expect(onClose).toHaveBeenCalledTimes(1);
    await userEvent.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalledTimes(2);

    rerender(false);
    rerender(true);
    expect(screen.getByLabelText('First name')).toHaveValue('Ada');
  });
});
