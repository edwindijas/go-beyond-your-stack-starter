import type { RouteObject } from 'react-router';
import { ProfilePage } from './pages/ProfilePage';

export const profileRoutes: RouteObject[] = [
  { path: 'settings/profile', element: <ProfilePage /> },
];
