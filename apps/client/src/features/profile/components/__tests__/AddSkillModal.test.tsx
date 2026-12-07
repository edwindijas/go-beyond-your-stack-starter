import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from 'styled-components';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { profileApi } from '../../api/profileApi';
import type { UserSkillEntry } from '../../schemas/profileSchemas';
import { AddSkillModal } from '../AddSkillModal';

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

const entry: UserSkillEntry = {
  id: 'u1',
  skill: { id: 2, name: 'React', type: 'framework' },
  skill_level: 'basic',
  locked: false,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
};

const renderModal = (props: { onClose?: () => void; onSuccess?: (m: string) => void } = {}) => {
  const onClose = props.onClose ?? vi.fn();
  const onSuccess = props.onSuccess ?? vi.fn();
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const view = render(
    <QueryClientProvider client={client}>
      <ThemeProvider theme={theme}>
        <AddSkillModal open onClose={onClose} onSuccess={onSuccess} />
      </ThemeProvider>
    </QueryClientProvider>,
  );
  return { onClose, onSuccess, view };
};

const saveButton = () => screen.getByRole('button', { name: /^(Save|Saving…)$/ });

beforeEach(() => {
  vi.resetAllMocks();
  api.listAvailableSkills.mockResolvedValue([
    { id: 1, name: 'Go', type: 'language' },
    { id: 2, name: 'React', type: 'framework' },
  ]);
});

describe('AddSkillModal', () => {
  it('renders nothing while closed', () => {
    render(
      <QueryClientProvider client={new QueryClient()}>
        <ThemeProvider theme={theme}>
          <AddSkillModal open={false} onClose={vi.fn()} onSuccess={vi.fn()} />
        </ThemeProvider>
      </QueryClientProvider>,
    );
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(api.listAvailableSkills).not.toHaveBeenCalled();
  });

  it('shows loading, then options, with Basic selected and Save disabled', async () => {
    renderModal();
    expect(screen.getByText('Loading skills…')).toBeInTheDocument();
    expect(await screen.findByRole('option', { name: 'Go' })).toBeInTheDocument();
    expect(screen.getByRole('radio', { name: 'Basic' })).toBeChecked();
    expect(screen.getByRole('radio', { name: 'Intermediate' })).not.toBeChecked();
    expect(screen.getByRole('radio', { name: 'Advanced' })).not.toBeChecked();
    expect(saveButton()).toBeDisabled();
  });

  it('shows an empty message and keeps Save disabled', async () => {
    api.listAvailableSkills.mockResolvedValue([]);
    renderModal();
    expect(await screen.findByText(/no more skills to add/i)).toBeInTheDocument();
    expect(saveButton()).toBeDisabled();
  });

  it('shows a load error and retries', async () => {
    api.listAvailableSkills.mockRejectedValueOnce(new Error('Boom'));
    renderModal();
    expect(await screen.findByRole('alert')).toHaveTextContent('Boom');
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await screen.findByRole('option', { name: 'Go' })).toBeInTheDocument();
    expect(api.listAvailableSkills).toHaveBeenCalledTimes(2);
  });

  it('sends the selection, closes and reports success', async () => {
    api.addSkill.mockResolvedValue(entry);
    const { onClose, onSuccess } = renderModal();
    await screen.findByRole('option', { name: 'React' });
    await userEvent.selectOptions(screen.getByLabelText('Skill'), 'React');
    await userEvent.click(screen.getByRole('radio', { name: 'Advanced' }));
    await userEvent.click(saveButton());
    await waitFor(() =>
      expect(api.addSkill.mock.calls[0]?.[0]).toEqual({ skill_id: 2, skill_level: 'advanced' }),
    );
    await waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(onSuccess).toHaveBeenCalledWith('React added to your profile.');
  });

  it('disables Save while the add is pending', async () => {
    api.addSkill.mockReturnValue(new Promise(() => {}));
    renderModal();
    await screen.findByRole('option', { name: 'Go' });
    await userEvent.selectOptions(screen.getByLabelText('Skill'), 'Go');
    await userEvent.click(saveButton());
    await waitFor(() => expect(saveButton()).toBeDisabled());
  });

  it('stays open and keeps the selection when the add fails', async () => {
    api.addSkill.mockRejectedValue(new Error('Already added'));
    const { onClose, onSuccess } = renderModal();
    await screen.findByRole('option', { name: 'Go' });
    await userEvent.selectOptions(screen.getByLabelText('Skill'), 'Go');
    await userEvent.click(screen.getByRole('radio', { name: 'Intermediate' }));
    await userEvent.click(saveButton());
    expect(await screen.findByRole('alert')).toHaveTextContent('Already added');
    expect(screen.getByLabelText('Skill')).toHaveValue('1');
    expect(screen.getByRole('radio', { name: 'Intermediate' })).toBeChecked();
    expect(onClose).not.toHaveBeenCalled();
    expect(onSuccess).not.toHaveBeenCalled();
  });

  it('closes on Cancel and Escape without saving', async () => {
    const { onClose } = renderModal();
    await screen.findByRole('option', { name: 'Go' });
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }));
    expect(onClose).toHaveBeenCalledTimes(1);
    await userEvent.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalledTimes(2);
    expect(api.addSkill).not.toHaveBeenCalled();
  });

  it('resets the selection when reopened', async () => {
    const client = new QueryClient();
    const ui = (open: boolean) => (
      <QueryClientProvider client={client}>
        <ThemeProvider theme={theme}>
          <AddSkillModal open={open} onClose={vi.fn()} onSuccess={vi.fn()} />
        </ThemeProvider>
      </QueryClientProvider>
    );
    const { rerender } = render(ui(true));
    await screen.findByRole('option', { name: 'Go' });
    await userEvent.selectOptions(screen.getByLabelText('Skill'), 'Go');
    await userEvent.click(screen.getByRole('radio', { name: 'Advanced' }));
    rerender(ui(false));
    rerender(ui(true));
    expect(await screen.findByLabelText('Skill')).toHaveValue('');
    expect(screen.getByRole('radio', { name: 'Basic' })).toBeChecked();
  });
});
