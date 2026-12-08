import { useQuery } from '@tanstack/react-query';
import { learningPathsApi } from '../api/learningPathsApi';
import type { TaskOverview } from '../schemas/overviewSchemas';
import { learningPathsKeys } from './learningPathsKeys';

export const useTaskOverview = (pathId: number | null, taskId: number | null) =>
  useQuery<TaskOverview, Error>({
    queryKey: learningPathsKeys.taskOverview(pathId ?? 0, taskId ?? 0),
    queryFn: () => learningPathsApi.getTaskOverview(pathId as number, taskId as number),
    enabled: pathId !== null && taskId !== null,
    retry: false,
  });
