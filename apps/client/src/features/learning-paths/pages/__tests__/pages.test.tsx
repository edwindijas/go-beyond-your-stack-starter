import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { learningPathsApi } from '../../api/learningPathsApi';
import { learningPathsRoutes } from '../../learning-paths.routes';
import { LearningPathsPage } from '../LearningPathsPage';

vi.mock('../../api/learningPathsApi', () => ({
  learningPathsApi: {
    listSkills: vi.fn(),
    listUserPaths: vi.fn(),
    listUserSkills: vi.fn(),
  },
}));

const api = vi.mocked(learningPathsApi);
const skill = (id: number, name: string, type = 'language') => ({ id, name, type });

const SKILLS = [
  skill(1, 'JavaScript'),
  skill(2, 'Python'),
  skill(3, 'SQL', 'database'),
  skill(4, 'React', 'library'),
];
const PATHS = [
  {
    id: 90,
    skill: SKILLS[0]!,
    completed: false,
    started_at: '2024-01-01T00:00:00Z',
    updated_at: '2024-01-01T00:00:00Z',
  },
];

const seed = (
  opts: { paths?: typeof PATHS; userSkills?: { id: string; skill: (typeof SKILLS)[0] }[] } = {},
) => {
  api.listSkills.mockResolvedValue(SKILLS);
  api.listUserPaths.mockResolvedValue(opts.paths ?? PATHS);
  api.listUserSkills.mockResolvedValue(opts.userSkills ?? [{ id: 'u1', skill: SKILLS[1]! }]);
};

const renderAt = (url: string) => {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createMemoryRouter([...learningPathsRoutes.map((r) => ({ ...r }))], {
    initialEntries: [url],
  });
  return render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
};

beforeEach(() => vi.resetAllMocks());

describe('LearningPathsPage', () => {
  it('shows skeletons while loading', () => {
    api.listSkills.mockReturnValue(new Promise(() => {}));
    api.listUserPaths.mockReturnValue(new Promise(() => {}));
    api.listUserSkills.mockReturnValue(new Promise(() => {}));
    renderAt('/learning-paths');
    expect(screen.getAllByTestId('skill-skeleton').length).toBeGreaterThan(0);
  });

  it('lists started paths and filters held and started skills from Explore', async () => {
    seed();
    renderAt('/learning-paths');
    const cont = await screen.findByRole('region', { name: 'Continue Learning' });
    expect(cont).toHaveTextContent('JavaScript');
    expect(cont).toHaveTextContent('Currently learning');
    const explore = screen.getByRole('region', { name: 'Explore Skills' });
    expect(explore).toHaveTextContent('SQL');
    expect(explore).toHaveTextContent('React');
    expect(explore).not.toHaveTextContent('JavaScript');
    expect(explore).not.toHaveTextContent('Python');
  });

  it('hides Continue Learning when there are no paths', async () => {
    seed({ paths: [] });
    renderAt('/learning-paths');
    await screen.findByRole('region', { name: 'Explore Skills' });
    expect(screen.queryByRole('region', { name: 'Continue Learning' })).not.toBeInTheDocument();
  });

  it('shows an empty message when nothing is left to explore', async () => {
    api.listSkills.mockResolvedValue([SKILLS[0]!]);
    api.listUserPaths.mockResolvedValue(PATHS);
    api.listUserSkills.mockResolvedValue([]);
    renderAt('/learning-paths');
    expect(await screen.findByText(/No other skills are available/)).toBeInTheDocument();
  });

  it('shows an error and retries', async () => {
    api.listSkills.mockRejectedValueOnce(new Error('boom'));
    api.listUserPaths.mockResolvedValue([]);
    api.listUserSkills.mockResolvedValue([]);
    renderAt('/learning-paths');
    expect(await screen.findByRole('alert')).toHaveTextContent('boom');
    api.listSkills.mockResolvedValue(SKILLS);
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await screen.findByRole('region', { name: 'Explore Skills' })).toBeInTheDocument();
  });

  it('navigates to the right detail route from each section', async () => {
    seed();
    renderAt('/learning-paths');
    const cont = await screen.findByRole('region', { name: 'Continue Learning' });
    expect(cont.querySelector('a')).toHaveAttribute('href', '/learning-path/user/90');
    const explore = screen.getByRole('region', { name: 'Explore Skills' });
    const hrefs = Array.from(explore.querySelectorAll('a')).map((a) => a.getAttribute('href'));
    expect(hrefs).toEqual(['/learning-path/path/3', '/learning-path/path/4']);
  });
});

describe('detail pages', () => {
  it('shows a new path with 0% progress and Start Learning', async () => {
    seed();
    renderAt('/learning-path/path/3');
    expect(await screen.findByRole('heading', { level: 1, name: 'SQL' })).toBeInTheDocument();
    expect(screen.getByText(/Get ready to explore something new!.*SQL/)).toBeInTheDocument();
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '0');
    expect(screen.getByRole('button', { name: 'Start Learning' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /Back to Learning Paths/ })).toHaveAttribute(
      'href',
      '/learning-paths',
    );
  });

  it('resolves a user path by user_path.id, not skill id', async () => {
    seed();
    renderAt('/learning-path/user/90');
    expect(
      await screen.findByRole('heading', { level: 1, name: 'JavaScript' }),
    ).toBeInTheDocument();
    expect(screen.getByText(/Welcome back!.*JavaScript/)).toBeInTheDocument();
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '35');
    expect(screen.getByRole('button', { name: 'Continue Learning' })).toBeInTheDocument();
  });

  it('does not treat a skill id as a user path id', async () => {
    seed();
    renderAt('/learning-path/user/1');
    expect(await screen.findByText(/couldn't find that learning path/)).toBeInTheDocument();
  });

  it('shows not found for an unknown or malformed id', async () => {
    seed();
    renderAt('/learning-path/path/abc');
    expect(await screen.findByText(/couldn't find that learning path/)).toBeInTheDocument();
  });
});

describe('MemoryRouter wrapper sanity', () => {
  it('renders the listing page inside a router', async () => {
    seed();
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <ThemeProvider theme={theme}>
        <QueryClientProvider client={queryClient}>
          <MemoryRouter>
            <LearningPathsPage />
          </MemoryRouter>
        </QueryClientProvider>
      </ThemeProvider>,
    );
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Learning Paths' }),
    ).toBeInTheDocument();
  });
});
