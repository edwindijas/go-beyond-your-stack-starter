import type { RouteObject } from 'react-router';
import { RequireGuest } from './components/RouteGuard';
import { SignInPage } from './pages/SignInPage';
import { SignUpPage } from './pages/SignUpPage';

export const authRoutes: RouteObject[] = [
  {
    element: <RequireGuest />,
    children: [
      { path: 'signin', element: <SignInPage /> },
      { path: 'signup', element: <SignUpPage /> },
    ],
  },
];
