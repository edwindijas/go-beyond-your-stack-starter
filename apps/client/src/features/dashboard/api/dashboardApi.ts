import { ApiError, apiRequest } from '@/features/auth';
import { dashboardSchema, type Dashboard } from '../schemas/dashboardSchemas';

const DASHBOARD_PATH = '/api/v1/users/me/dashboard';

export const dashboardApi = {
  /**
   * The signed-in user's learning overview. `timeZone` is an IANA name; the
   * server uses it to decide which calendar day a completed task belongs to.
   */
  getDashboard: async (timeZone: string): Promise<Dashboard> => {
    const data = await apiRequest(`${DASHBOARD_PATH}?tz=${encodeURIComponent(timeZone)}`, {
      method: 'GET',
    });
    const parsed = dashboardSchema.safeParse(data);
    if (!parsed.success) {
      throw new ApiError('Unexpected response from the server', 200);
    }
    return parsed.data;
  },
};
