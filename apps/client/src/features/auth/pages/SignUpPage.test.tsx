import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { vi } from 'vitest';
import { theme } from '@/theme';
import { ApiError } from '../api/authApi';
import type { AuthData } from '../api/authApi';
import { useAuth } from '../hooks/useAuth';
import { SignUpPage } from './SignUpPage';

vi.mock('../hooks/useAuth');

const signUp = vi.fn<(body: unknown) => Promise<AuthData>>();

const mockAuth = (signUpPending = false) => {
  vi.mocked(useAuth).mockReturnValue({ signUp, signUpPending } as unknown as ReturnType<
    typeof useAuth
  >);
};

const renderPage = () => {
  const router = createMemoryRouter(
    [
      { path: '/', element: <p>Home page</p> },
      { path: '/signup', element: <SignUpPage /> },
      { path: '/signin', element: <p>Sign in page</p> },
    ],
    { initialEntries: ['/signup'] },
  );
  render(
    <ThemeProvider theme={theme}>
      <RouterProvider router={router} />
    </ThemeProvider>,
  );
  return router;
};

const fillValid = async (user: ReturnType<typeof userEvent.setup>, username = '') => {
  await user.type(screen.getByLabelText(/first name/i), 'Ada');
  await user.type(screen.getByLabelText(/last name/i), 'Lovelace');
  if (username !== '') {
    await user.type(screen.getByLabelText(/username/i), username);
  }
  await user.type(screen.getByLabelText(/email/i), 'Ada@Example.com');
  await user.type(screen.getByLabelText(/^password/i), 'password1');
};

describe('SignUpPage', () => {
  beforeEach(() => {
    signUp.mockReset();
    mockAuth();
  });

  it('shows field errors and does not call signUp for invalid input (11.2)', async () => {
    const user = userEvent.setup();
    renderPage();

    await user.click(screen.getByRole('button', { name: /sign up/i }));

    expect(signUp).not.toHaveBeenCalled();
    expect(screen.getByText('First name is required')).toBeInTheDocument();
    expect(screen.getByText('Last name is required')).toBeInTheDocument();
    expect(screen.getByText('Email is required')).toBeInTheDocument();
    expect(screen.getByText('Password must be at least 8 characters')).toBeInTheDocument();
  });

  it('calls signUp with parsed data, omitting an empty username, and navigates home with replace (11.3)', async () => {
    signUp.mockResolvedValue({} as AuthData);
    const user = userEvent.setup();
    const router = renderPage();

    await fillValid(user);
    await user.click(screen.getByRole('button', { name: /sign up/i }));

    expect(signUp).toHaveBeenCalledTimes(1);
    const body = signUp.mock.calls[0]?.[0] as Record<string, unknown>;
    expect(body).toEqual({
      first_name: 'Ada',
      last_name: 'Lovelace',
      email: 'ada@example.com',
      password: 'password1',
    });
    expect('username' in body && body.username !== undefined).toBe(false);
    expect(await screen.findByText('Home page')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/');
    expect(router.state.historyAction).toBe('REPLACE');
  });

  it('includes a provided username in the submitted data (11.3)', async () => {
    signUp.mockResolvedValue({} as AuthData);
    const user = userEvent.setup();
    renderPage();

    await fillValid(user, 'ada_l');
    await user.click(screen.getByRole('button', { name: /sign up/i }));

    expect(signUp).toHaveBeenCalledWith(expect.objectContaining({ username: 'ada_l' }));
  });

  it('disables the button and shows the pending label while pending (11.4)', () => {
    mockAuth(true);
    renderPage();

    const button = screen.getByRole('button', { name: 'Creating account…' });
    expect(button).toBeDisabled();
    expect(screen.queryByRole('button', { name: 'Sign up' })).not.toBeInTheDocument();
  });

  it.each([
    [409, 'Email already in use'],
    [422, 'Invalid sign up details'],
  ])('shows the %i ApiError message in an alert (11.5)', async (status, message) => {
    signUp.mockRejectedValue(new ApiError(message, status));
    const user = userEvent.setup();
    const router = renderPage();

    await fillValid(user);
    await user.click(screen.getByRole('button', { name: /sign up/i }));

    expect(await screen.findByRole('alert')).toHaveTextContent(message);
    expect(router.state.location.pathname).toBe('/signup');
  });

  it.each([
    ['network error', new ApiError('Failed to fetch', 0, true)],
    ['500 response', new ApiError('database exploded', 500)],
  ])('shows a generic retry message for a %s (11.6)', async (_label, error) => {
    signUp.mockRejectedValue(error);
    const user = userEvent.setup();
    renderPage();

    await fillValid(user);
    await user.click(screen.getByRole('button', { name: /sign up/i }));

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Something went wrong. Please try again.');
    expect(alert).not.toHaveTextContent(error.message);
  });

  it('links invalid fields to their errors with aria attributes (11.7)', async () => {
    const user = userEvent.setup();
    renderPage();

    const first = screen.getByLabelText(/first name/i);
    expect(first).toHaveAttribute('aria-invalid', 'false');
    expect(first).not.toHaveAttribute('aria-describedby');

    await user.click(screen.getByRole('button', { name: /sign up/i }));

    expect(first).toHaveAttribute('aria-invalid', 'true');
    const describedBy = first.getAttribute('aria-describedby');
    expect(describedBy).toBeTruthy();
    expect(document.getElementById(describedBy as string)).toHaveTextContent(
      'First name is required',
    );
  });

  it('uses a password input with autocomplete="new-password" (11.8)', () => {
    renderPage();

    const password = screen.getByLabelText(/^password/i);
    expect(password).toHaveAttribute('type', 'password');
    expect(password).toHaveAttribute('autocomplete', 'new-password');
  });

  it('links to /signin (11.1)', async () => {
    const user = userEvent.setup();
    const router = renderPage();

    const link = screen.getByRole('link', { name: /sign in/i });
    expect(link).toHaveAttribute('href', '/signin');
    await user.click(link);

    expect(router.state.location.pathname).toBe('/signin');
  });
});
