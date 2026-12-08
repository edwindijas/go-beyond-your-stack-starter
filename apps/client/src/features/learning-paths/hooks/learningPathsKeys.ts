export const learningPathsKeys = {
  skills: ['learning-paths', 'skills'] as const,
  userPaths: ['learning-paths', 'user-paths'] as const,
  userSkills: ['learning-paths', 'user-skills'] as const,
  overview: (pathId: number) => ['learning-paths', 'overview', pathId] as const,
  preview: (skillId: number) => ['learning-paths', 'preview', skillId] as const,
  tasks: (pathId: number) => ['learning-paths', 'tasks', pathId] as const,
  progress: (pathId: number) => ['learning-paths', 'progress', pathId] as const,
  taskOverview: (pathId: number, taskId: number) =>
    ['learning-paths', 'task-overview', pathId, taskId] as const,
  /** Prefix matching every task overview of one path. */
  taskOverviews: (pathId: number) => ['learning-paths', 'task-overview', pathId] as const,
};
