import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it } from 'vitest';
import { theme } from '@/theme';
import { illustrationFor } from '../skillIllustrationKind';
import { ProgressBar } from '../ProgressBar';
import { SkillCard } from '../SkillCard';
import { SkillIllustration } from '../SkillIllustration';

const wrap = (ui: React.ReactElement) =>
  render(
    <ThemeProvider theme={theme}>
      <MemoryRouter>{ui}</MemoryRouter>
    </ThemeProvider>,
  );

describe('illustrationFor', () => {
  it.each([
    ['React', 'library', 'react'],
    ['SQL', 'language', 'database'],
    ['PostgreSQL', 'database', 'database'],
    ['Anything', 'database', 'database'],
    ['JavaScript', 'language', 'monogram'],
    ['Python', 'language', 'monogram'],
    ['Haskell', 'language', 'code'],
  ])('%s (%s) uses %s', (name, type, kind) => {
    expect(illustrationFor(name, type).kind).toBe(kind);
  });

  it('keeps JavaScript distinct from Java', () => {
    expect(illustrationFor('JavaScript', 'language')).toEqual({ kind: 'monogram', text: 'JS' });
    expect(illustrationFor('Java', 'language')).toEqual({ kind: 'monogram', text: 'JV' });
  });
});

describe('SkillIllustration', () => {
  it('renders the monogram for JavaScript', () => {
    wrap(<SkillIllustration name="JavaScript" type="language" />);
    expect(screen.getByText('JS')).toBeInTheDocument();
  });
});

describe('SkillCard', () => {
  it('shows Start Learning for explore and links to the route', () => {
    wrap(<SkillCard name="Go" type="language" to="/learning-path/path/3" variant="explore" />);
    expect(screen.getByRole('heading', { name: 'Go' })).toBeInTheDocument();
    expect(screen.getByText('Start Learning')).toBeInTheDocument();
    expect(screen.getByRole('link')).toHaveAttribute('href', '/learning-path/path/3');
  });

  it('shows the learning status and Continue Learning for continue', () => {
    wrap(<SkillCard name="Go" type="language" to="/learning-path/user/9" variant="continue" />);
    expect(screen.getByText('Currently learning')).toBeInTheDocument();
    expect(screen.getByText('Continue Learning')).toBeInTheDocument();
    expect(screen.getByRole('link')).toHaveAttribute('href', '/learning-path/user/9');
  });
});

describe('ProgressBar', () => {
  it('exposes the percentage and counts', () => {
    wrap(<ProgressBar percent={35} completed={7} remaining={13} />);
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '35');
    expect(screen.getByText('35%')).toBeInTheDocument();
    expect(screen.getByText('Completed: 7 concepts')).toBeInTheDocument();
    expect(screen.getByText('Remaining: 13 concepts')).toBeInTheDocument();
  });

  it('clamps out-of-range values', () => {
    wrap(<ProgressBar percent={140} completed={0} remaining={0} />);
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '100');
  });
});
