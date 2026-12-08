// The dashboard may not import the learning-paths feature, so these route
// builders mirror the routes it registers.

/** Learning paths discovery page. */
export const LEARNING_PATHS_ROUTE = '/learning-paths';

/** Overview of a started path. `pathId` is a `user_path.id`. */
export const pathOverviewRoute = (pathId: number): string => `/learning-path/user/${pathId}`;

/** One task of a started path. */
export const taskOverviewRoute = (pathId: number, taskId: number): string =>
  `/learning-path/user/${pathId}/task/${taskId}`;
