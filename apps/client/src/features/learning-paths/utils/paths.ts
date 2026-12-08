/** Route to a skill the user has not started. `skillId` is a `skills.id`. */
export const newPathRoute = (skillId: number): string => `/learning-path/path/${skillId}`;

/** Route to a path the user has started. `userPathId` is a `user_path.id`. */
export const userPathRoute = (userPathId: number): string => `/learning-path/user/${userPathId}`;

export const LISTING_ROUTE = '/learning-paths';
/** Route to one task of a started path. */
export const taskRoute = (userPathId: number, taskId: number): string =>
  `/learning-path/user/${userPathId}/task/${taskId}`;

/** Route to the full-page quiz of one task. */
export const solveRoute = (userPathId: number, taskId: number): string =>
  `${taskRoute(userPathId, taskId)}/solve`;
