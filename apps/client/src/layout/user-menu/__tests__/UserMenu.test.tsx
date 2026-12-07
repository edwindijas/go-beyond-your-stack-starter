import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { UserMenu, type UserMenuProps } from '../UserMenu';

const renderMenu = (props: Partial<UserMenuProps> = {}) => {
  const onLogout = vi.fn();
  const onNavigate = vi.fn();
  render(
    <MemoryRouter>
      <ThemeProvider theme={theme}>
        <p data-testid="outside">outside</p>
        <UserMenu
          name="Ada Lovelace"
          initials="AL"
          onLogout={onLogout}
          onNavigate={onNavigate}
          {...props}
        />
      </ThemeProvider>
    </MemoryRouter>,
  );
  return { onLogout, onNavigate, trigger: screen.getByRole('button', { name: /Ada Lovelace/ }) };
};

describe('UserMenu', () => {
  it('lists three items in order with hrefs for the links', async () => {
    const { trigger } = renderMenu();
    await userEvent.click(trigger);
    const items = screen.getAllByRole('menuitem');
    expect(items.map((i) => i.textContent)).toEqual(['Edit Profile', 'Account Settings', 'Logout']);
    expect(items.slice(0, 2).map((i) => i.getAttribute('href'))).toEqual([
      '/settings/profile',
      '/settings/account',
    ]);
  });

  it('has no Edit Skills item', async () => {
    const { trigger } = renderMenu();
    await userEvent.click(trigger);
    expect(screen.queryByRole('menuitem', { name: 'Edit Skills' })).not.toBeInTheDocument();
  });

  it('closes on pointerdown outside', async () => {
    const { trigger } = renderMenu();
    await userEvent.click(trigger);
    expect(screen.getByRole('menu')).toBeInTheDocument();
    fireEvent.pointerDown(screen.getByTestId('outside'));
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(trigger).toHaveAttribute('aria-expanded', 'false');
  });

  it('closes on Escape and refocuses the trigger', async () => {
    const { trigger } = renderMenu();
    await userEvent.click(trigger);
    screen.getAllByRole('menuitem')[1].focus();
    await userEvent.keyboard('{Escape}');
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(trigger).toHaveFocus();
  });

  it.each(['Edit Profile', 'Account Settings', 'Logout'])(
    'selecting %s closes the menu and calls onNavigate',
    async (label) => {
      const { trigger, onNavigate } = renderMenu();
      await userEvent.click(trigger);
      await userEvent.click(screen.getByRole('menuitem', { name: label }));
      expect(screen.queryByRole('menu')).not.toBeInTheDocument();
      expect(onNavigate).toHaveBeenCalledTimes(1);
    },
  );

  it('calls onLogout once when Logout is selected', async () => {
    const { trigger, onLogout } = renderMenu();
    await userEvent.click(trigger);
    await userEvent.click(screen.getByRole('menuitem', { name: 'Logout' }));
    expect(onLogout).toHaveBeenCalledTimes(1);
  });

  it('disables Logout while logoutPending', async () => {
    const { trigger, onLogout } = renderMenu({ logoutPending: true });
    await userEvent.click(trigger);
    const logout = screen.getByRole('menuitem', { name: 'Logout' });
    expect(logout).toBeDisabled();
    await userEvent.click(logout);
    expect(onLogout).not.toHaveBeenCalled();
  });
});
