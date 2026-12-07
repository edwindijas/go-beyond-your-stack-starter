import type { RouteObject } from 'react-router';
import { SkillsPage } from './pages/SkillsPage';

export const skillsRoutes: RouteObject[] = [{ path: 'skills', element: <SkillsPage /> }];
