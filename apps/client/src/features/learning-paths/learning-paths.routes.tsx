import type { RouteObject } from 'react-router';
import { LearningPathsPage } from './pages/LearningPathsPage';
import { NewPathDetailPage } from './pages/NewPathDetailPage';
import { UserPathDetailPage } from './pages/UserPathDetailPage';

export const learningPathsRoutes: RouteObject[] = [
  { path: 'learning-paths', element: <LearningPathsPage /> },
  { path: 'learning-path/path/:pathId', element: <NewPathDetailPage /> },
  { path: 'learning-path/user/:userPathId', element: <UserPathDetailPage /> },
];
