import type { RouteObject } from 'react-router';
import { LearningPathsPage } from './pages/LearningPathsPage';

export const learningPathsRoutes: RouteObject[] = [
  { path: 'learning-paths', element: <LearningPathsPage /> },
];
