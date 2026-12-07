import { Navigate } from 'react-router';
import type { RouteObject } from 'react-router';
import { AccountSettingsPage } from './pages/AccountSettingsPage';
export const settingsRoutes: RouteObject[] = [
  { path: 'settings/skills', element: <Navigate to="/settings/profile" replace /> },
  { path: 'settings/account', element: <AccountSettingsPage /> },
];
