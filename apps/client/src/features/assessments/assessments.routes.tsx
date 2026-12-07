import type { RouteObject } from 'react-router';
import { AssessmentsPage } from './pages/AssessmentsPage';

export const assessmentsRoutes: RouteObject[] = [
  { path: 'assessments', element: <AssessmentsPage /> },
];
