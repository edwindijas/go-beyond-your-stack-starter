import { render, screen, within } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it, vi } from 'vitest';
import { ThemeProvider } from 'styled-components';
import { theme } from '@/theme';
import { Sidebar } from '../Sidebar';

const renderSidebar = () =>
  render(
    <ThemeProvider theme={theme}>
      <MemoryRouter initialEntries={['/dashboard']}>
        <Sidebar user={{ name: 'Ada Lovelace', initials: 'AL' }} onLogout={vi.fn()} />
      </MemoryRouter>
    </ThemeProvider>,
  );

describe('Sidebar', () => {
  it('shows the brand first, linking to /dashboard', () => {
    renderSidebar();
    const aside = screen.getByRole('complementary');
    const brand = screen.getByRole('link', { name: 'DeepDive' });
    expect(brand).toHaveAttribute('href', '/dashboard');
    expect(aside.firstElementChild).toBe(brand);
  });

  it('renders six nav items in order with their hrefs', () => {
    renderSidebar();
    const links = within(screen.getByRole('navigation', { name: 'Main' })).getAllByRole('link');
    expect(links.map((a) => [a.textContent, a.getAttribute('href')])).toEqual([
      ['Overview', '/dashboard'],
      ['My Skills', '/skills'],
      ['Learning Paths', '/learning-paths'],
      ['Skill Gap', '/skill-gap'],
      ['Assessments', '/assessments'],
      ['Progress', '/progress'],
    ]);
  });

  it('marks nav icons as decorative', () => {
    renderSidebar();
    const links = within(screen.getByRole('navigation', { name: 'Main' })).getAllByRole('link');
    for (const link of links) {
      const svg = link.querySelector('svg');
      expect(svg).not.toBeNull();
      expect(svg).toHaveAttribute('aria-hidden', 'true');
    }
  });

  it('puts the user menu last, after the brand and nav', () => {
    renderSidebar();
    const aside = screen.getByRole('complementary');
    const trigger = screen.getByRole('button', { name: /Ada Lovelace/ });
    expect(trigger).toHaveAttribute('aria-haspopup', 'menu');
    expect(aside.lastElementChild).toContainElement(trigger);
    const nav = screen.getByRole('navigation', { name: 'Main' });
    expect(nav.compareDocumentPosition(trigger) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });
});
