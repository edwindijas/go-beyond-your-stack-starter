import type { RouteObject } from 'react-router';
import { LearningPathsPage } from './pages/LearningPathsPage';
import { OverviewPage } from './pages/OverviewPage';
import { PreviewPage } from './pages/PreviewPage';
import { SolveRedirect } from './pages/SolveRedirect';
import { TaskPage } from './pages/TaskPage';

export const learningPathsRoutes: RouteObject[] = [
  { path: 'learning-paths', element: <LearningPathsPage /> },
  { path: 'learning-path/path/:skillId', element: <PreviewPage /> },
  { path: 'learning-path/user/:userPathId', element: <OverviewPage /> },
  { path: 'learning-path/user/:userPathId/task/:taskId', element: <TaskPage /> },
  { path: 'learning-path/user/:userPathId/task/:taskId/solve', element: <SolveRedirect /> },
];
