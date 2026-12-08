import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { profileApi } from '../../api/profileApi';
import type { AvailableSkill, UserSkillEntry } from '../../schemas/profileSchemas';
import { SkillPicker } from '../SkillPicker';

vi.mock('../../api/profileApi', () => ({
  profileApi: {
    getProfile: vi.fn(),
    updateProfile: vi.fn(),
    listAvailableSkills: vi.fn(),
    addSkill: vi.fn(),
    updateSkill: vi.fn(),
    removeSkill: vi.fn(),
  },
}));

const api = vi.mocked(profileApi);

const catalogue: AvailableSkill[] = [
  { id: 1, name: 'Angular', type: 'framework' },
  { id: 2, name: 'Docker', type: 'tool' },
  { id: 3, name: 'Golang', type: 'language' },
  { id: 4, name: 'React.js', type: 'framework' },
];

const entryFor = (skill: AvailableSkill): UserSkillEntry => ({
  id: `u${skill.id}`,
  skill,
  skill_level: 'basic',
  locked: false,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
});

const renderPicker = (open = true) => {
  const onClose = vi.fn();
  const onSuccess = vi.fn();
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider client={client}>
        <SkillPicker open={open} onClose={onClose} onSuccess={onSuccess} />
      </QueryClientProvider>
    </ThemeProvider>,
  );
  return { onClose, onSuccess };
};

const option = (name: string) => screen.findByRole('button', { name: new RegExp(`^${name}`) });
const addButton = () => screen.getByRole('button', { name: /^(Add Skills|Adding…)$/ });

beforeEach(() => {
  vi.resetAllMocks();
  api.listAvailableSkills.mockResolvedValue(catalogue);
});

describe('SkillPicker', () => {
  it('renders nothing while closed', () => {
    renderPicker(false);
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('has the title and description, and focuses the search field', async () => {
    renderPicker();
    const dialog = screen.getByRole('dialog', { name: 'Add Skills' });
    expect(dialog).toHaveAccessibleDescription(
      'Search and select the skills you want to add to your profile.',
    );
    await option('Docker');
    expect(screen.getByLabelText('Search skills')).toHaveFocus();
  });

  it('shows available skills at once, popular first then by category', async () => {
    renderPicker();
    await option('Docker');
    const headings = screen.getAllByRole('heading', { level: 3 }).map((h) => h.textContent);
    expect(headings).toEqual(['Popular skills', 'Frameworks']);
    const popular = screen.getByRole('region', { name: 'Popular skills' });
    expect(
      within(popular)
        .getAllByRole('button')
        .map((b) => b.textContent),
    ).toEqual(['React.jsFramework', 'GolangLanguage', 'DockerTool']);
  });

  it('filters case-insensitively as the user types and reports the match count', async () => {
    renderPicker();
    await option('Docker');
    await userEvent.type(screen.getByLabelText('Search skills'), 'rEaCt');
    expect(screen.getByRole('button', { name: /^React\.js/ })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /^Docker/ })).toBeNull();
    expect(screen.getByText('1 skill found')).toBeInTheDocument();
  });

  it('says when nothing matches', async () => {
    renderPicker();
    await option('Docker');
    await userEvent.type(screen.getByLabelText('Search skills'), 'zzz');
    expect(screen.getByText('No skills match “zzz”.')).toBeInTheDocument();
  });

  it('selects and deselects, keeps a count, and disables Add Skills when empty', async () => {
    renderPicker();
    const docker = await option('Docker');
    expect(addButton()).toBeDisabled();
    expect(screen.getByText('0 skills selected')).toBeInTheDocument();

    await userEvent.click(docker);
    expect(docker).toHaveAttribute('aria-pressed', 'true');
    await userEvent.click(await option('Angular'));
    expect(screen.getByText('2 skills selected')).toBeInTheDocument();
    expect(screen.getByText('Angular, Docker')).toBeInTheDocument();
    expect(addButton()).toBeEnabled();

    await userEvent.click(docker);
    expect(docker).toHaveAttribute('aria-pressed', 'false');
    expect(screen.getByText('1 skill selected')).toBeInTheDocument();
  });

  it('keeps the selection while the search changes, and clears it with Clear', async () => {
    renderPicker();
    await userEvent.click(await option('Docker'));
    await userEvent.type(screen.getByLabelText('Search skills'), 'angular');
    await userEvent.click(await option('Angular'));
    expect(screen.getByText('2 skills selected')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Clear' }));
    expect(screen.getByText('0 skills selected')).toBeInTheDocument();
  });

  it('adds every selected skill at the basic level, then closes and announces', async () => {
    api.addSkill.mockImplementation(async ({ skill_id }) =>
      entryFor(catalogue.find((s) => s.id === skill_id) as AvailableSkill),
    );
    const { onClose, onSuccess } = renderPicker();
    await userEvent.click(await option('Docker'));
    await userEvent.click(await option('Angular'));
    await userEvent.click(addButton());
    await waitFor(() => expect(onClose).toHaveBeenCalledOnce());
    expect(api.addSkill).toHaveBeenCalledTimes(2);
    expect(api.addSkill).toHaveBeenCalledWith({ skill_id: 2, skill_level: 'basic' });
    expect(api.addSkill).toHaveBeenCalledWith({ skill_id: 1, skill_level: 'basic' });
    expect(onSuccess).toHaveBeenCalledWith('2 skills added to your profile.');
  });

  it('names the skill when only one is added', async () => {
    api.addSkill.mockResolvedValue(entryFor(catalogue[1]));
    const { onSuccess } = renderPicker();
    await userEvent.click(await option('Docker'));
    await userEvent.click(addButton());
    await waitFor(() => expect(onSuccess).toHaveBeenCalledWith('Docker added to your profile.'));
  });

  it('blocks duplicate submissions while saving', async () => {
    let resolve: (e: UserSkillEntry) => void = () => {};
    api.addSkill.mockReturnValue(new Promise((r) => (resolve = r)));
    renderPicker();
    await userEvent.click(await option('Docker'));
    await userEvent.click(addButton());
    expect(addButton()).toBeDisabled();
    expect(addButton()).toHaveTextContent('Adding…');
    await userEvent.click(addButton());
    expect(api.addSkill).toHaveBeenCalledTimes(1);
    resolve(entryFor(catalogue[1]));
  });

  it('stays open on a partial failure, keeps the failed skill selected and shows the reason', async () => {
    api.addSkill.mockImplementation(async ({ skill_id }) => {
      if (skill_id === 1) throw new Error('User already has this skill');
      return entryFor(catalogue[1]);
    });
    const { onClose, onSuccess } = renderPicker();
    await userEvent.click(await option('Docker'));
    await userEvent.click(await option('Angular'));
    await userEvent.click(addButton());
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Could not add Angular. User already has this skill',
    );
    expect(onClose).not.toHaveBeenCalled();
    expect(onSuccess).toHaveBeenCalledWith('Docker added to your profile.');
    expect(screen.getByRole('button', { name: /^Angular/ })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
  });

  it('shows a loading error with Retry', async () => {
    api.listAvailableSkills.mockRejectedValueOnce(new Error('boom'));
    renderPicker();
    expect(await screen.findByRole('alert')).toHaveTextContent('boom');
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await option('Docker')).toBeInTheDocument();
  });

  it('says when there is nothing left to add', async () => {
    api.listAvailableSkills.mockResolvedValue([]);
    renderPicker();
    expect(await screen.findByText('There are no more skills to add.')).toBeInTheDocument();
  });

  it('closes on Cancel and on Escape', async () => {
    const { onClose } = renderPicker();
    await option('Docker');
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }));
    await userEvent.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalledTimes(2);
  });

  it('toggles an option with the keyboard', async () => {
    renderPicker();
    const docker = await option('Docker');
    docker.focus();
    await userEvent.keyboard('{Enter}');
    expect(docker).toHaveAttribute('aria-pressed', 'true');
    await userEvent.keyboard(' ');
    expect(docker).toHaveAttribute('aria-pressed', 'false');
  });
});
