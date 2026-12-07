import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { ApiError } from '../api/authApi';
import { useAuth } from '../hooks/useAuth';
import { SignInPage } from './SignInPage';

vi.mock('../hooks/useAuth');

const signIn = vi.fn();

const mockAuth = (signInPending = false) => {
  vi.mocked(useAuth).mockReturnValue({ signIn, signInPending } as unknown as ReturnType<
    typeof useAuth
  >);
};

const renderPage = () => {
  const router = createMemoryRouter(
    [
      { path: '/signin', element: <SignInPage /> },
      { path: '/signup', element: <p>Sign up page</p> },
      { path: '/', element: <p>Home page</p> },
    ],
    { initialEntries: ['/signin'] },
  );
  render(
    <ThemeProvider theme={theme}>
      <RouterProvider router={router} />
    </ThemeProvider>,
  );
  return router;
};

const fill = async (email: string, password: string) => {
  const user = userEvent.setup();
  if (email) await user.type(screen.getByLabelText('Email'), email);
  if (password) await user.type(screen.getByLabelText('Password'), password);
  return user;
};

describe('SignInPage', () => {
  beforeEach(() => {
    signIn.mockReset();
    mockAuth();
  });

  it('shows field errors and does not call signIn for invalid input', async () => {
    renderPage();
    const user = await fill('not-an-email', '');
    await user.click(screen.getByRole('button', { name: 'Sign in' }));

    expect(await screen.findByText('Enter a valid email')).toBeInTheDocument();
    expect(screen.getByText('Password is required')).toBeInTheDocument();
    expect(signIn).not.toHaveBeenCalled();
  });

  it('wires aria-invalid and aria-describedby to the field errors', async () => {
    renderPage();
    const email = screen.getByLabelText('Email');
    const password = screen.getByLabelText('Password');
    expect(email).not.toHaveAttribute('aria-invalid');
    expect(email).not.toHaveAttribute('aria-describedby');

    await userEvent.setup().click(screen.getByRole('button', { name: 'Sign in' }));

    await screen.findByText('Email is required');
    expect(email).toHaveAttribute('aria-invalid', 'true');
    expect(email).toHaveAccessibleDescription('Email is required');
    expect(password).toHaveAttribute('aria-invalid', 'true');
    expect(password).toHaveAccessibleDescription('Password is required');
  });

  it('calls signIn with the credentials and navigates to / with replace', async () => {
    signIn.mockResolvedValue({});
    const router = renderPage();
    const user = await fill('Ada@Example.com', 'secret123');
    await user.click(screen.getByRole('button', { name: 'Sign in' }));

    await waitFor(() => expect(screen.getByText('Home page')).toBeInTheDocument());
    expect(signIn).toHaveBeenCalledTimes(1);
    expect(signIn).toHaveBeenCalledWith({ email: 'ada@example.com', password: 'secret123' });
    expect(router.state.location.pathname).toBe('/');
    expect(router.state.historyAction).toBe('REPLACE');
  });

  it('disables the button and shows the pending label while signing in', () => {
    mockAuth(true);
    renderPage();
    const button = screen.getByRole('button', { name: 'Signing in…' });
    expect(button).toBeDisabled();
  });

  it.each([
    [401, 'Invalid email or password'],
    [422, 'Email is not allowed'],
  ])('shows the %i message in an alert and keeps the email', async (status, message) => {
    signIn.mockRejectedValue(new ApiError(message, status));
    renderPage();
    const user = await fill('ada@example.com', 'secret123');
    await user.click(screen.getByRole('button', { name: 'Sign in' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(message);
    expect(screen.getByLabelText('Email')).toHaveValue('ada@example.com');
  });

  it.each([
    ['network failure', new ApiError('Network error', 0, true)],
    ['5xx', new ApiError('Boom internal detail', 500)],
  ])('shows a generic retry message on %s', async (_label, error) => {
    signIn.mockRejectedValue(error);
    renderPage();
    const user = await fill('ada@example.com', 'secret123');
    await user.click(screen.getByRole('button', { name: 'Sign in' }));

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Something went wrong. Please try again.');
    expect(alert).not.toHaveTextContent('Boom');
  });

  it('renders the password field as a current-password input', () => {
    renderPage();
    const password = screen.getByLabelText('Password');
    expect(password).toHaveAttribute('type', 'password');
    expect(password).toHaveAttribute('autocomplete', 'current-password');
  });

  it('links to /signup', async () => {
    renderPage();
    const link = screen.getByRole('link', { name: 'Create one' });
    expect(link).toHaveAttribute('href', '/signup');
    await userEvent.setup().click(link);
    expect(await screen.findByText('Sign up page')).toBeInTheDocument();
  });
});
