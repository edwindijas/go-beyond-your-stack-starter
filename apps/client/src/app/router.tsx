import { createBrowserRouter, Navigate, type RouteObject } from 'react-router';
import { assessmentsRoutes } from '@/features/assessments';
import { authRoutes, RequireAuth } from '@/features/auth';
import { dashboardRoutes } from '@/features/dashboard';
import { learningPathsRoutes } from '@/features/learning-paths';
import { profileRoutes } from '@/features/profile';
import { progressRoutes } from '@/features/progress';
import { settingsRoutes } from '@/features/settings';
import { skillGapRoutes } from '@/features/skill-gap';
import { skillsRoutes } from '@/features/skills';
import { SettingsLayout } from '@/layout/settings';
import { Shell } from '@/layout/shell';
import { AuthenticatedLayout } from './AuthenticatedLayout';
import { NotFoundPage } from './NotFoundPage';

export const routes: RouteObject[] = [
  { index: true, element: <Navigate to="/dashboard" replace /> },
  {
    Component: RequireAuth,
    children: [
      {
        Component: AuthenticatedLayout,
        children: [
          ...dashboardRoutes,
          ...skillsRoutes,
          ...learningPathsRoutes,
          ...skillGapRoutes,
          ...assessmentsRoutes,
          ...progressRoutes,
          { Component: SettingsLayout, children: [...profileRoutes, ...settingsRoutes] },
        ],
      },
    ],
  },
  {
    Component: Shell,
    children: [...authRoutes, { path: '*', Component: NotFoundPage }],
  },
];

export function createAppRouter() {
  return createBrowserRouter(routes);
}
