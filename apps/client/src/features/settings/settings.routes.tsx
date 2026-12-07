import type { RouteObject } from 'react-router';
import { AccountSettingsPage } from './pages/AccountSettingsPage';
import { EditProfilePage } from './pages/EditProfilePage';
import { EditSkillsPage } from './pages/EditSkillsPage';

export const settingsRoutes: RouteObject[] = [
  { path: 'settings/profile', element: <EditProfilePage /> },
  { path: 'settings/skills', element: <EditSkillsPage /> },
  { path: 'settings/account', element: <AccountSettingsPage /> },
];
