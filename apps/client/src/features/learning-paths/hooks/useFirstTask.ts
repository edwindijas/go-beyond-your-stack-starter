import { useQueryClient } from '@tanstack/react-query';
import { learningPathsApi } from '../api/learningPathsApi';
import type { TaskItem } from '../schemas/overviewSchemas';
import { learningPathsKeys } from './learningPathsKeys';

/** Returns a function that loads the tasks of a path and resolves with the first one in order. */
export const useFirstTask = () => {
  const queryClient = useQueryClient();
  return async (pathId: number): Promise<TaskItem | null> => {
    const tasks = await queryClient.fetchQuery({
      queryKey: learningPathsKeys.tasks(pathId),
      queryFn: () => learningPathsApi.listTasks(pathId),
      staleTime: 0,
    });
    return tasks[0] ?? null;
  };
};
