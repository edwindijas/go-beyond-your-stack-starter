import { useQuery } from '@tanstack/react-query';
import { learningPathsApi } from '../api/learningPathsApi';
import type { TaskWorkspaceOverview } from '../schemas/taskSchemas';
import { learningPathsKeys } from './learningPathsKeys';

/** Slim task overview. A locked task fails with an `ApiError` (403) whose `data` has `current_task_id`. */
export const useTaskWorkspaceOverview = (pathId: number | null, taskId: number | null) =>
  useQuery<TaskWorkspaceOverview, Error>({
    queryKey: learningPathsKeys.taskWorkspaceOverview(pathId ?? 0, taskId ?? 0),
    queryFn: () => learningPathsApi.getTaskWorkspaceOverview(pathId as number, taskId as number),
    enabled: pathId !== null && taskId !== null,
    retry: false,
  });
