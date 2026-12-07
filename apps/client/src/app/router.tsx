import { createBrowserRouter, type RouteObject } from 'react-router';
import { authRoutes } from '@/features/auth';
import { dashboardRoutes } from '@/features/dashboard';
import { Shell } from '@/layout/shell';
import { NotFoundPage } from './NotFoundPage';

export const routes: RouteObject[] = [
  {
    path: '/',
    Component: Shell,
    children: [...dashboardRoutes, ...authRoutes, { path: '*', Component: NotFoundPage }],
  },
];

export function createAppRouter() {
  return createBrowserRouter(routes);
}
