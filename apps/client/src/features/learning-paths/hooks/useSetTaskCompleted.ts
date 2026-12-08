import { useMutation, useQueryClient } from '@tanstack/react-query';
import { learningPathsApi } from '../api/learningPathsApi';
import type { TaskOverview } from '../schemas/overviewSchemas';
import { learningPathsKeys } from './learningPathsKeys';

export type SetTaskCompletedVariables = {
  pathId: number;
  taskId: number;
  completed: boolean;
};

export const useSetTaskCompleted = () => {
  const queryClient = useQueryClient();
  return useMutation<TaskOverview, Error, SetTaskCompletedVariables>({
    mutationFn: ({ pathId, taskId, completed }) =>
      learningPathsApi.setTaskCompleted(pathId, taskId, completed),
    onSuccess: async (_data, { pathId }) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.overview(pathId) }),
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.userPaths }),
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.tasks(pathId) }),
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.progress(pathId) }),
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.taskOverviews(pathId) }),
      ]);
    },
  });
};
