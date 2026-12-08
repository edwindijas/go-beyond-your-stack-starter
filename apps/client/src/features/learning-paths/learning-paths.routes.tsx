import type { RouteObject } from 'react-router';
import { LearningPathsPage } from './pages/LearningPathsPage';
import { OverviewPage } from './pages/OverviewPage';
import { PreviewPage } from './pages/PreviewPage';
import { SolveTaskPage } from './pages/SolveTaskPage';
import { TaskOverviewPage } from './pages/TaskOverviewPage';

export const learningPathsRoutes: RouteObject[] = [
  { path: 'learning-paths', element: <LearningPathsPage /> },
  { path: 'learning-path/path/:skillId', element: <PreviewPage /> },
  { path: 'learning-path/user/:userPathId', element: <OverviewPage /> },
  { path: 'learning-path/user/:userPathId/task/:taskId', element: <TaskOverviewPage /> },
  { path: 'learning-path/user/:userPathId/task/:taskId/solve', element: <SolveTaskPage /> },
];
