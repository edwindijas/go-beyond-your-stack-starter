import { beforeEach, describe, expect, it, vi } from 'vitest';
import { apiRequest } from '@/features/auth';
import { activeDashboard } from '../../schemas/__tests__/testdata/dashboardFixtures';
import { dashboardApi } from '../dashboardApi';

vi.mock('@/features/auth', () => ({
  apiRequest: vi.fn(),
  ApiError: class ApiError extends Error {
    constructor(
      message: string,
      readonly status: number,
    ) {
      super(message);
    }
  },
}));

const request = vi.mocked(apiRequest);

beforeEach(() => vi.resetAllMocks());

describe('dashboardApi.getDashboard', () => {
  it('sends the time zone and returns the parsed dashboard', async () => {
    request.mockResolvedValue(activeDashboard);
    await expect(dashboardApi.getDashboard('Europe/Berlin')).resolves.toEqual(activeDashboard);
    expect(request).toHaveBeenCalledWith('/api/v1/users/me/dashboard?tz=Europe%2FBerlin', {
      method: 'GET',
    });
  });

  it('rejects a response with an unexpected shape', async () => {
    request.mockResolvedValue({ stats: {}, streak: null, paths: 'nope' });
    await expect(dashboardApi.getDashboard('UTC')).rejects.toThrow('Unexpected response');
  });

  it('passes request errors through', async () => {
    request.mockRejectedValue(new Error('boom'));
    await expect(dashboardApi.getDashboard('UTC')).rejects.toThrow('boom');
  });
});
