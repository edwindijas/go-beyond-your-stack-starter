import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { describe, expect, it, vi } from 'vitest';
import { ThemeProvider } from 'styled-components';
import { theme } from '@/theme';
import { SkillsIcon } from '../../icons';
import { NavItem } from '../NavItem';

const renderAt = (path: string, onNavigate?: () => void) =>
  render(
    <ThemeProvider theme={theme}>
      <MemoryRouter initialEntries={[path]}>
        <NavItem label="My Skills" to="/skills" Icon={SkillsIcon} onNavigate={onNavigate} />
      </MemoryRouter>
    </ThemeProvider>,
  );

describe('NavItem', () => {
  it('marks the link current when the path matches exactly', () => {
    renderAt('/skills');
    expect(screen.getByRole('link', { name: 'My Skills' })).toHaveAttribute('aria-current', 'page');
  });

  it('is not current on a different or nested path', () => {
    renderAt('/skills/extra');
    expect(screen.getByRole('link', { name: 'My Skills' })).not.toHaveAttribute('aria-current');
  });

  it('calls onNavigate when selected', async () => {
    const onNavigate = vi.fn();
    renderAt('/', onNavigate);
    await userEvent.click(screen.getByRole('link', { name: 'My Skills' }));
    expect(onNavigate).toHaveBeenCalledTimes(1);
  });
});
