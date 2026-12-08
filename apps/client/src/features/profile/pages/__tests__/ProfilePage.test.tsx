import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { theme } from '@/theme';
import { profileApi } from '../../api/profileApi';
import type { Profile } from '../../schemas/profileSchemas';
import { ProfilePage } from '../ProfilePage';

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

const ID = '3f2b8c1e-0000-4000-8000-000000000001';

const profile: Profile = {
  first_name: 'Ada',
  last_name: 'Lovelace',
  username: 'ada',
  email: 'ada@example.com',
  skills: [
    {
      id: ID,
      skill: { id: 3, name: 'Go', type: 'language' },
      skill_level: 'basic',
      locked: false,
      created_at: '2024-01-01T00:00:00Z',
      updated_at: '2024-01-01T00:00:00Z',
    },
  ],
};

const renderPage = () => {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <ThemeProvider theme={theme}>
      <QueryClientProvider client={queryClient}>
        <ProfilePage />
      </QueryClientProvider>
    </ThemeProvider>,
  );
};

describe('ProfilePage', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('shows the heading, subtitle and a loading state', () => {
    vi.mocked(profileApi.getProfile).mockReturnValue(new Promise(() => {}));
    renderPage();
    expect(screen.getByRole('heading', { level: 1, name: 'Profile' })).toBeInTheDocument();
    expect(screen.getByText('Manage your personal information and skills.')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Loading profile');
  });

  it('shows details then skills, without database ids', async () => {
    vi.mocked(profileApi.getProfile).mockResolvedValue(profile);
    const { container } = renderPage();
    const details = await screen.findByRole('heading', { name: 'Personal Information' });
    const skills = screen.getByRole('heading', { name: 'My Skills' });
    expect(details.compareDocumentPosition(skills) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(screen.getByText('Go')).toBeInTheDocument();
    expect(container.textContent).not.toContain(ID);
  });

  it('shows an error with Retry that reloads the profile', async () => {
    vi.mocked(profileApi.getProfile).mockRejectedValueOnce(new Error('boom'));
    vi.mocked(profileApi.getProfile).mockResolvedValue(profile);
    renderPage();
    expect(await screen.findByRole('alert')).toHaveTextContent('boom');
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(
      await screen.findByRole('heading', { name: 'Personal Information' }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('announces success after saving the profile', async () => {
    vi.mocked(profileApi.getProfile).mockResolvedValue(profile);
    vi.mocked(profileApi.updateProfile).mockResolvedValue({ ...profile, first_name: 'Grace' });
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const input = screen.getByLabelText('First Name');
    await userEvent.clear(input);
    await userEvent.type(input, 'Grace');
    await userEvent.click(screen.getByRole('button', { name: 'Save changes' }));
    expect(await screen.findByText('Profile updated.')).toBeInTheDocument();
    expect(screen.getByText('Profile updated.').closest('[role="status"]')).not.toBeNull();
  });

  it('opens the add skill and edit skill modals', async () => {
    vi.mocked(profileApi.getProfile).mockResolvedValue(profile);
    vi.mocked(profileApi.listAvailableSkills).mockResolvedValue([]);
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Add Skill' }));
    expect(screen.getByRole('dialog', { name: 'Add Skills' })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Edit Go' }));
    expect(screen.getByRole('dialog', { name: 'Edit skill' })).toBeInTheDocument();
  });
});
