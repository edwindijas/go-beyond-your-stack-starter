import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError, authApi } from '@/features/auth';
import { theme } from '@/theme';
import { ChangePasswordForm } from '../ChangePasswordForm';

vi.mock('@/features/auth', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/features/auth')>();
  return { ...actual, authApi: { ...actual.authApi, changePassword: vi.fn() } };
});

const change = vi.mocked(authApi.changePassword);

const renderForm = (onSuccess = vi.fn()) => {
  render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { mutations: { retry: false } } })}
      >
        <ChangePasswordForm onSuccess={onSuccess} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
  return onSuccess;
};

const fill = async (current: string, next: string, confirm: string) => {
  if (current) await userEvent.type(screen.getByLabelText('Current Password'), current);
  if (next) await userEvent.type(screen.getByLabelText('New Password'), next);
  if (confirm) await userEvent.type(screen.getByLabelText('Confirm New Password'), confirm);
};

const submit = () =>
  userEvent.click(screen.getByRole('button', { name: /^(Update password|Updating…)$/ }));

beforeEach(() => {
  vi.resetAllMocks();
});

describe('ChangePasswordForm', () => {
  it('uses password inputs with suitable autocomplete values', () => {
    renderForm();
    expect(screen.getByLabelText('Current Password')).toHaveAttribute('type', 'password');
    expect(screen.getByLabelText('Current Password')).toHaveAttribute(
      'autocomplete',
      'current-password',
    );
    expect(screen.getByLabelText('New Password')).toHaveAttribute('autocomplete', 'new-password');
    expect(screen.getByLabelText('Confirm New Password')).toHaveAttribute('type', 'password');
  });

  it('shows and hides each password independently', async () => {
    renderForm();
    const current = screen.getByLabelText('Current Password');
    const toggle = screen.getByRole('button', { name: 'Show current password' });
    await userEvent.click(toggle);
    expect(current).toHaveAttribute('type', 'text');
    expect(toggle).toHaveAccessibleName('Hide current password');
    expect(screen.getByLabelText('New Password')).toHaveAttribute('type', 'password');
    await userEvent.click(toggle);
    expect(current).toHaveAttribute('type', 'password');
  });

  it('shows required-field messages without calling the API', async () => {
    renderForm();
    await submit();
    expect(screen.getByText('Current password is required')).toBeInTheDocument();
    expect(screen.getByText('New password is required')).toBeInTheDocument();
    expect(screen.getByText('Confirm your new password')).toBeInTheDocument();
    expect(change).not.toHaveBeenCalled();
  });

  it('shows the policy and mismatch messages', async () => {
    renderForm();
    await fill('old password', 'short', 'different');
    await submit();
    expect(screen.getByText('Password must be at least 8 characters')).toBeInTheDocument();
    expect(screen.getByText('Passwords do not match')).toBeInTheDocument();
    expect(change).not.toHaveBeenCalled();
  });

  it('sends only the current and new password, clears the form and announces success', async () => {
    let resolve: () => void = () => {};
    change.mockReturnValue(new Promise<void>((r) => (resolve = r)));
    const onSuccess = renderForm();
    await fill('old password', 'new password 1', 'new password 1');
    await submit();
    expect(screen.getByRole('button', { name: 'Updating…' })).toBeDisabled();
    expect(change).toHaveBeenCalledWith({
      current_password: 'old password',
      new_password: 'new password 1',
    });
    resolve();
    await vi.waitFor(() => expect(onSuccess).toHaveBeenCalledWith('Password updated.'));
    expect(screen.getByLabelText('Current Password')).toHaveValue('');
    expect(screen.getByLabelText('New Password')).toHaveValue('');
  });

  it('shows an incorrect current password on that field', async () => {
    change.mockRejectedValue(new ApiError('Current password is incorrect', 422));
    renderForm();
    await fill('wrong password', 'new password 1', 'new password 1');
    await submit();
    expect(await screen.findByText('Current password is incorrect')).toBeInTheDocument();
    expect(screen.getByLabelText('Current Password')).toHaveAttribute('aria-invalid', 'true');
    expect(screen.queryByRole('alert')).toBeNull();
    expect(screen.getByLabelText('New Password')).toHaveValue('new password 1');
  });

  it('shows other server validation messages on the new password', async () => {
    change.mockRejectedValue(new ApiError('Validation failed: new_password: too weak', 422));
    renderForm();
    await fill('old password', 'new password 1', 'new password 1');
    await submit();
    expect(await screen.findByText(/too weak/)).toBeInTheDocument();
    expect(screen.getByLabelText('New Password')).toHaveAttribute('aria-invalid', 'true');
  });

  it('shows unexpected errors in an alert', async () => {
    change.mockRejectedValue(new ApiError('Internal server error', 500));
    renderForm();
    await fill('old password', 'new password 1', 'new password 1');
    await submit();
    expect(await screen.findByRole('alert')).toHaveTextContent('Internal server error');
  });
});
