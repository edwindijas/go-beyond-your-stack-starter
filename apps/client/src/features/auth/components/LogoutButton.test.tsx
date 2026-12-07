import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { vi } from 'vitest';
import { theme } from '@/theme';
import { useAuth } from '../hooks/useAuth';
import { LogoutButton } from './LogoutButton';

vi.mock('../hooks/useAuth');

const mockAuth = (signOut: () => Promise<void>, signOutPending = false) => {
  vi.mocked(useAuth).mockReturnValue({ signOut, signOutPending } as ReturnType<typeof useAuth>);
};

const renderButton = () => {
  const router = createMemoryRouter(
    [
      { path: '/', element: <LogoutButton /> },
      { path: '/signin', element: <p>Sign in page</p> },
    ],
    { initialEntries: ['/'] },
  );
  render(
    <ThemeProvider theme={theme}>
      <RouterProvider router={router} />
    </ThemeProvider>,
  );
  return router;
};

describe('LogoutButton', () => {
  afterEach(() => {
    vi.resetAllMocks();
  });

  it('calls signOut with no arguments when clicked', async () => {
    const signOut = vi.fn().mockResolvedValue(undefined);
    mockAuth(signOut);
    renderButton();

    await userEvent.click(screen.getByRole('button', { name: 'Log out' }));

    expect(signOut).toHaveBeenCalledTimes(1);
    expect(signOut).toHaveBeenCalledWith();
  });

  it('is disabled while sign-out is pending', () => {
    mockAuth(vi.fn(), true);
    renderButton();

    expect(screen.getByRole('button', { name: 'Log out' })).toBeDisabled();
  });

  it('navigates to /signin with replace after sign-out succeeds', async () => {
    mockAuth(vi.fn().mockResolvedValue(undefined));
    const router = renderButton();

    await userEvent.click(screen.getByRole('button', { name: 'Log out' }));

    await waitFor(() => expect(router.state.location.pathname).toBe('/signin'));
    expect(screen.getByText('Sign in page')).toBeInTheDocument();
    // replace: the previous entry is gone, so history holds only /signin.
    expect(router.state.historyAction).toBe('REPLACE');
  });

  it('navigates to /signin with replace when sign-out fails', async () => {
    mockAuth(vi.fn().mockRejectedValue(new Error('network down')));
    const router = renderButton();

    await userEvent.click(screen.getByRole('button', { name: 'Log out' }));

    await waitFor(() => expect(router.state.location.pathname).toBe('/signin'));
    expect(router.state.historyAction).toBe('REPLACE');
  });
});
