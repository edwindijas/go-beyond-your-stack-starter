export const learningPathsKeys = {
  skills: ['learning-paths', 'skills'] as const,
  userPaths: ['learning-paths', 'user-paths'] as const,
  userSkills: ['learning-paths', 'user-skills'] as const,
  overview: (pathId: number) => ['learning-paths', 'overview', pathId] as const,
  preview: (skillId: number) => ['learning-paths', 'preview', skillId] as const,
  tasks: (pathId: number) => ['learning-paths', 'tasks', pathId] as const,
  progress: (pathId: number) => ['learning-paths', 'progress', pathId] as const,
  /** Key of the slim task workspace overview (under the `taskOverviews` prefix). */
  taskWorkspaceOverview: (pathId: number, taskId: number) =>
    ['learning-paths', 'task-overview', pathId, taskId, 'workspace'] as const,
  /** Prefix matching every task overview of one path. */
  taskOverviews: (pathId: number) => ['learning-paths', 'task-overview', pathId] as const,
  /** Key of one task's question. */
  question: (pathId: number, taskId: number, language?: string) =>
    ['learning-paths', 'question', pathId, taskId, language ?? null] as const,
  /** Key of one task's latest stored submission. */
  latestSubmission: (pathId: number, taskId: number) =>
    ['learning-paths', 'latest-submission', pathId, taskId] as const,
  /**
   * Prefix of every dashboard query. The dashboard feature owns these keys
   * (`dashboardKeys.all` in features/dashboard/hooks/dashboardKeys.ts). It is
   * repeated here so this feature does not import across features.
   */
  dashboard: ['dashboard'] as const,
};
