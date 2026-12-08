import type { DashboardPath } from '../schemas/dashboardSchemas';
import { taskOverviewRoute, pathOverviewRoute } from './routes';

const time = (iso: string | null): number => (iso === null ? -Infinity : Date.parse(iso));

/** Paths that are not completed, most recently worked on first. */
export const activePaths = (paths: readonly DashboardPath[]): DashboardPath[] =>
  paths
    .filter((p) => p.status !== 'completed')
    .map((p, index) => ({ p, index }))
    .sort((a, b) => time(b.p.last_activity_at) - time(a.p.last_activity_at) || a.index - b.index)
    .map(({ p }) => p);

export const completedPaths = (paths: readonly DashboardPath[]): DashboardPath[] =>
  paths.filter((p) => p.status === 'completed');

/** The task overview of the path's next task, or the path overview when none is left. */
export const goToTasksRoute = (path: DashboardPath): string =>
  path.next_task_id === null
    ? pathOverviewRoute(path.id)
    : taskOverviewRoute(path.id, path.next_task_id);
