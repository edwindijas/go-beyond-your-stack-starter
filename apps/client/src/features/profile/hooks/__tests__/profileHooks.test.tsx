import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { authKeys } from '@/features/auth';
import { profileApi } from '../../api/profileApi';
import type { Profile, UserSkillEntry } from '../../schemas/profileSchemas';
import { useAddSkills } from '../useAddSkills';
import { useAvailableSkills } from '../useAvailableSkills';
import { useProfile } from '../useProfile';
import { useRemoveSkill } from '../useRemoveSkill';
import { useUpdateProfile } from '../useUpdateProfile';
import { useUpdateSkill } from '../useUpdateSkill';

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

const profile: Profile = {
  first_name: 'Ada',
  last_name: 'Lovelace',
  username: null,
  email: 'ada@example.com',
  skills: [],
};

const entry: UserSkillEntry = {
  id: 'u1',
  skill: { id: 1, name: 'Go', type: 'language' },
  skill_level: 'basic',
  locked: false,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
};

const setup = () => {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const spy = vi.spyOn(client, 'invalidateQueries');
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
  return { wrapper, spy };
};

const invalidatedKeys = (spy: ReturnType<typeof setup>['spy']) =>
  spy.mock.calls.map(([filters]) => filters?.queryKey);

beforeEach(() => {
  vi.resetAllMocks();
});

describe('profile query hooks', () => {
  it('useProfile loads the profile', async () => {
    api.getProfile.mockResolvedValue(profile);
    const { wrapper } = setup();
    const { result } = renderHook(() => useProfile(), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toEqual(profile);
  });

  it('useProfile exposes errors', async () => {
    api.getProfile.mockRejectedValue(new Error('boom'));
    const { wrapper } = setup();
    const { result } = renderHook(() => useProfile(), { wrapper });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(result.current.error?.message).toBe('boom');
  });

  it('useAvailableSkills loads when enabled and stays idle when disabled', async () => {
    api.listAvailableSkills.mockResolvedValue([{ id: 2, name: 'Rust', type: 'language' }]);
    const { wrapper } = setup();
    const off = renderHook(() => useAvailableSkills({ enabled: false }), { wrapper });
    expect(off.result.current.fetchStatus).toBe('idle');
    expect(api.listAvailableSkills).not.toHaveBeenCalled();

    const on = renderHook(() => useAvailableSkills(), { wrapper });
    await waitFor(() => expect(on.result.current.isSuccess).toBe(true));
    expect(on.result.current.data).toHaveLength(1);
  });
});

describe('profile mutation hooks', () => {
  it('useUpdateProfile invalidates profile and auth me', async () => {
    api.updateProfile.mockResolvedValue(profile);
    const { wrapper, spy } = setup();
    const { result } = renderHook(() => useUpdateProfile(), { wrapper });
    await act(() =>
      result.current.mutateAsync({ first_name: 'Ada', last_name: 'L', username: '' }),
    );
    const keys = invalidatedKeys(spy);
    expect(keys).toContainEqual(['profile']);
    expect(keys).toContainEqual([...authKeys.me]);
  });

  it('useAddSkills adds each skill at the basic level and invalidates profile and available skills', async () => {
    api.addSkill.mockResolvedValue(entry);
    const { wrapper, spy } = setup();
    const { result } = renderHook(() => useAddSkills(), { wrapper });
    const skills = [
      { id: 1, name: 'Go', type: 'language' },
      { id: 2, name: 'React', type: 'framework' },
    ];
    const outcome = await act(() => result.current.mutateAsync(skills));
    expect(api.addSkill).toHaveBeenCalledWith({ skill_id: 1, skill_level: 'basic' });
    expect(api.addSkill).toHaveBeenCalledWith({ skill_id: 2, skill_level: 'basic' });
    expect(outcome.added).toEqual(skills);
    expect(outcome.failed).toEqual([]);
    const keys = invalidatedKeys(spy);
    expect(keys).toContainEqual(['profile']);
    expect(keys).toContainEqual(['profile', 'available-skills']);
  });

  it('useAddSkills reports the skills that failed and still refreshes', async () => {
    api.addSkill
      .mockResolvedValueOnce(entry)
      .mockRejectedValueOnce(new Error('User already has this skill'));
    const { wrapper, spy } = setup();
    const { result } = renderHook(() => useAddSkills(), { wrapper });
    const skills = [
      { id: 1, name: 'Go', type: 'language' },
      { id: 2, name: 'React', type: 'framework' },
    ];
    const outcome = await act(() => result.current.mutateAsync(skills));
    expect(outcome.added).toEqual([skills[0]]);
    expect(outcome.failed).toEqual([{ skill: skills[1], message: 'User already has this skill' }]);
    expect(invalidatedKeys(spy)).toContainEqual(['profile']);
  });

  it('useUpdateSkill sends id and level and invalidates profile only', async () => {
    api.updateSkill.mockResolvedValue({ ...entry, skill_level: 'advanced' });
    const { wrapper, spy } = setup();
    const { result } = renderHook(() => useUpdateSkill(), { wrapper });
    await act(() => result.current.mutateAsync({ id: 'u1', input: { skill_level: 'advanced' } }));
    expect(api.updateSkill).toHaveBeenCalledWith('u1', { skill_level: 'advanced' });
    expect(invalidatedKeys(spy)).toEqual([['profile']]);
  });

  it('useRemoveSkill invalidates profile and available skills', async () => {
    api.removeSkill.mockResolvedValue(undefined);
    const { wrapper, spy } = setup();
    const { result } = renderHook(() => useRemoveSkill(), { wrapper });
    await act(() => result.current.mutateAsync('u1'));
    expect(api.removeSkill).toHaveBeenCalledWith('u1');
    const keys = invalidatedKeys(spy);
    expect(keys).toContainEqual(['profile']);
    expect(keys).toContainEqual(['profile', 'available-skills']);
  });

  it('does not invalidate when the mutation fails', async () => {
    api.removeSkill.mockRejectedValue(new Error('locked'));
    const { wrapper, spy } = setup();
    const { result } = renderHook(() => useRemoveSkill(), { wrapper });
    await act(async () => {
      await result.current.mutateAsync('u1').catch(() => undefined);
    });
    expect(spy).not.toHaveBeenCalled();
    await waitFor(() => expect(result.current.error?.message).toBe('locked'));
  });
});
