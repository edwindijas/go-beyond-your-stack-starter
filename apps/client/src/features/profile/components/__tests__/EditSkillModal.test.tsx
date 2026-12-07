import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { profileApi } from '../../api/profileApi';
import type { UserSkillEntry } from '../../schemas/profileSchemas';
import { EditSkillModal, LOCKED_SKILL_MESSAGE } from '../EditSkillModal';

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

const makeSkill = (overrides: Partial<UserSkillEntry> = {}): UserSkillEntry => ({
  id: 'u1',
  skill: { id: 1, name: 'Go', type: 'language' },
  skill_level: 'intermediate',
  locked: false,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
  ...overrides,
});

const ui = (skill: UserSkillEntry, open: boolean, onClose = vi.fn(), onSuccess = vi.fn()) => (
  <ThemeProvider theme={theme}>
    <EditSkillModal open={open} skill={skill} onClose={onClose} onSuccess={onSuccess} />
  </ThemeProvider>
);

const renderModal = (skill: UserSkillEntry) => {
  const onClose = vi.fn();
  const onSuccess = vi.fn();
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const wrap = (open: boolean) => (
    <QueryClientProvider client={client}>{ui(skill, open, onClose, onSuccess)}</QueryClientProvider>
  );
  const view = render(wrap(true));
  return { onClose, onSuccess, rerender: (open: boolean) => view.rerender(wrap(open)) };
};

const saveButton = () => screen.getByRole('button', { name: /^(Save|Saving…)$/ });

beforeEach(() => {
  vi.resetAllMocks();
});

describe('EditSkillModal', () => {
  it('renders nothing while closed', () => {
    render(
      <QueryClientProvider client={new QueryClient()}>
        {ui(makeSkill(), false)}
      </QueryClientProvider>,
    );
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('shows the name read-only and the current level selected', () => {
    renderModal(makeSkill());
    expect(screen.getByText('Go')).toBeInTheDocument();
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
    expect(screen.getByRole('radio', { name: 'Intermediate' })).toBeChecked();
    expect(screen.getByRole('radio', { name: 'Basic' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Remove skill' })).toBeEnabled();
    expect(saveButton()).toBeDisabled();
  });

  it('enables Save only when the level differs, then saves and reports success', async () => {
    api.updateSkill.mockResolvedValue(makeSkill({ skill_level: 'advanced' }));
    const { onClose, onSuccess } = renderModal(makeSkill());
    await userEvent.click(screen.getByRole('radio', { name: 'Advanced' }));
    expect(saveButton()).toBeEnabled();
    await userEvent.click(screen.getByRole('radio', { name: 'Intermediate' }));
    expect(saveButton()).toBeDisabled();
    await userEvent.click(screen.getByRole('radio', { name: 'Advanced' }));
    await userEvent.click(saveButton());
    await waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(api.updateSkill.mock.calls[0]).toEqual(['u1', { skill_level: 'advanced' }]);
    expect(onSuccess).toHaveBeenCalledWith('Go level updated.');
  });

  it('stays open and shows the error when the update fails', async () => {
    api.updateSkill.mockRejectedValue(new Error('Skill is locked'));
    const { onClose, onSuccess } = renderModal(makeSkill());
    await userEvent.click(screen.getByRole('radio', { name: 'Basic' }));
    await userEvent.click(saveButton());
    expect(await screen.findByRole('alert')).toHaveTextContent('Skill is locked');
    expect(onClose).not.toHaveBeenCalled();
    expect(onSuccess).not.toHaveBeenCalled();
    expect(screen.getByRole('radio', { name: 'Basic' })).toBeChecked();
  });

  it('asks for confirmation before removing, and can back out', async () => {
    renderModal(makeSkill());
    await userEvent.click(screen.getByRole('button', { name: 'Remove skill' }));
    expect(screen.getByRole('status')).toHaveTextContent('Remove Go from your profile?');
    expect(api.removeSkill).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole('button', { name: 'Keep skill' }));
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Remove skill' })).toBeInTheDocument();
  });

  it('removes after confirmation, closes and reports success', async () => {
    api.removeSkill.mockResolvedValue(undefined);
    const { onClose, onSuccess } = renderModal(makeSkill());
    await userEvent.click(screen.getByRole('button', { name: 'Remove skill' }));
    await userEvent.click(screen.getByRole('button', { name: 'Confirm remove' }));
    await waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(api.removeSkill.mock.calls[0]?.[0]).toBe('u1');
    expect(onSuccess).toHaveBeenCalledWith('Go removed from your profile.');
  });

  it('stays open and shows the error when the removal fails', async () => {
    api.removeSkill.mockRejectedValue(new Error('Nope'));
    const { onClose } = renderModal(makeSkill());
    await userEvent.click(screen.getByRole('button', { name: 'Remove skill' }));
    await userEvent.click(screen.getByRole('button', { name: 'Confirm remove' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('Nope');
    expect(onClose).not.toHaveBeenCalled();
  });

  it('locks the form and hides Save and Remove for a locked skill', () => {
    renderModal(makeSkill({ locked: true }));
    expect(screen.getByText(LOCKED_SKILL_MESSAGE)).toBeInTheDocument();
    expect(LOCKED_SKILL_MESSAGE).toBe(
      'This skill level is locked because it was determined by an assessment. Retake the assessment to update it.',
    );
    for (const name of ['Basic', 'Intermediate', 'Advanced']) {
      expect(screen.getByRole('radio', { name })).toBeDisabled();
    }
    expect(screen.getByRole('radio', { name: 'Intermediate' })).toBeChecked();
    expect(screen.queryByRole('button', { name: /^Save/ })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Remove skill' })).not.toBeInTheDocument();
  });

  it('closes on Cancel and Escape without saving', async () => {
    const { onClose } = renderModal(makeSkill());
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }));
    expect(onClose).toHaveBeenCalledTimes(1);
    await userEvent.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalledTimes(2);
    expect(api.updateSkill).not.toHaveBeenCalled();
    expect(api.removeSkill).not.toHaveBeenCalled();
  });

  it('resets the selected level and confirm step when reopened', async () => {
    const { rerender } = renderModal(makeSkill());
    await userEvent.click(screen.getByRole('radio', { name: 'Advanced' }));
    await userEvent.click(screen.getByRole('button', { name: 'Remove skill' }));
    rerender(false);
    rerender(true);
    expect(screen.getByRole('radio', { name: 'Intermediate' })).toBeChecked();
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });
});
