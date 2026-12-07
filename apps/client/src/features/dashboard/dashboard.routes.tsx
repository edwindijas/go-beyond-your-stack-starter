import type { RouteObject } from 'react-router';
import { RequireAuth } from '@/features/auth';
import { DashboardPage } from './pages/DashboardPage';

export const dashboardRoutes: RouteObject[] = [
  { element: <RequireAuth />, children: [{ index: true, element: <DashboardPage /> }] },
];
