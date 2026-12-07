import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { ApiError } from '@/features/auth';
import { profileApi } from '../profileApi';

const envelope = (status: number, data: unknown = null, message = 'msg'): Response =>
  new Response(JSON.stringify({ success: status < 400, message, data }), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

const entry = {
  id: 'f47ac10b-58cc-4372-a567-0e02b2c3d479',
  skill: { id: 3, name: 'Go', type: 'language' },
  skill_level: 'basic',
  locked: false,
  created_at: '2024-01-01T00:00:00Z',
  updated_at: '2024-01-01T00:00:00Z',
};

const profile = {
  first_name: 'Ada',
  last_name: 'Lovelace',
  username: null,
  email: 'ada@example.com',
  skills: [entry],
};

describe('profileApi', () => {
  const fetchMock = vi.fn<typeof fetch>();

  beforeEach(() => {
    fetchMock.mockReset();
    vi.stubGlobal('fetch', fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  const lastCall = (): { url: string; init: RequestInit | undefined } => {
    const [url, init] = fetchMock.mock.calls[0] ?? [];
    return { url: String(url), init };
  };

  it('gets the profile', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, profile));

    await expect(profileApi.getProfile()).resolves.toEqual(profile);

    const { url, init } = lastCall();
    expect(url).toBe('/api/v1/users/me/profile');
    expect(init?.method).toBe('GET');
    expect(init?.credentials).toBe('include');
  });

  it('updates the profile with a PUT body', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, profile));
    const values = { first_name: 'Ada', last_name: 'Lovelace', username: '' };

    await profileApi.updateProfile(values);

    const { url, init } = lastCall();
    expect(url).toBe('/api/v1/users/me/profile');
    expect(init?.method).toBe('PUT');
    expect(JSON.parse(String(init?.body))).toEqual(values);
  });

  it('lists available skills', async () => {
    const list = [{ id: 1, name: 'Rust', type: 'language' }];
    fetchMock.mockResolvedValueOnce(envelope(200, list));

    await expect(profileApi.listAvailableSkills()).resolves.toEqual(list);

    const { url, init } = lastCall();
    expect(url).toBe('/api/v1/users/me/skills/available');
    expect(init?.method).toBe('GET');
  });

  it('adds a skill with a POST body', async () => {
    fetchMock.mockResolvedValueOnce(envelope(201, entry));

    await expect(profileApi.addSkill({ skill_id: 3, skill_level: 'basic' })).resolves.toEqual(
      entry,
    );

    const { url, init } = lastCall();
    expect(url).toBe('/api/v1/users/me/skills');
    expect(init?.method).toBe('POST');
    expect(JSON.parse(String(init?.body))).toEqual({ skill_id: 3, skill_level: 'basic' });
  });

  it('updates a skill level by id', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, { ...entry, skill_level: 'advanced' }));

    const result = await profileApi.updateSkill(entry.id, { skill_level: 'advanced' });

    expect(result.skill_level).toBe('advanced');
    const { url, init } = lastCall();
    expect(url).toBe(`/api/v1/users/me/skills/${entry.id}`);
    expect(init?.method).toBe('PUT');
    expect(JSON.parse(String(init?.body))).toEqual({ skill_level: 'advanced' });
  });

  it('removes a skill with DELETE and no body', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200));

    await expect(profileApi.removeSkill(entry.id)).resolves.toBeUndefined();

    const { url, init } = lastCall();
    expect(url).toBe(`/api/v1/users/me/skills/${entry.id}`);
    expect(init?.method).toBe('DELETE');
    expect(init?.body).toBeUndefined();
  });

  it('rejects a profile response that fails the schema', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, { ...profile, skills: null }));

    await expect(profileApi.getProfile()).rejects.toBeInstanceOf(ApiError);
  });

  it('rejects a skill entry with an unknown level', async () => {
    fetchMock.mockResolvedValueOnce(envelope(201, { ...entry, skill_level: 'expert' }));

    await expect(profileApi.addSkill({ skill_id: 3, skill_level: 'basic' })).rejects.toBeInstanceOf(
      ApiError,
    );
  });

  it('rejects a malformed available skills list', async () => {
    fetchMock.mockResolvedValueOnce(envelope(200, [{ id: 'x' }]));

    await expect(profileApi.listAvailableSkills()).rejects.toBeInstanceOf(ApiError);
  });

  it('propagates server errors with their message', async () => {
    fetchMock.mockResolvedValueOnce(envelope(409, null, 'This skill is locked'));

    await expect(profileApi.removeSkill(entry.id)).rejects.toMatchObject({
      status: 409,
      message: 'This skill is locked',
    });
  });
});
