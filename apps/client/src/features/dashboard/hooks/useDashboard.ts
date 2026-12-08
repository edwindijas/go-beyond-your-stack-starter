import { useQuery } from '@tanstack/react-query';
import { dashboardApi } from '../api/dashboardApi';
import type { Dashboard } from '../schemas/dashboardSchemas';
import { browserTimeZone } from '../utils/timeZone';
import { dashboardKeys } from './dashboardKeys';

/** The learning overview, calculated for the browser's local time zone. */
export const useDashboard = () => {
  const timeZone = browserTimeZone();
  return useQuery<Dashboard, Error>({
    queryKey: dashboardKeys.overview(timeZone),
    queryFn: () => dashboardApi.getDashboard(timeZone),
    retry: false,
  });
};
