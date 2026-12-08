import { useMutation, useQueryClient } from '@tanstack/react-query';
import { learningPathsApi } from '../api/learningPathsApi';
import type { StartResult } from '../schemas/overviewSchemas';
import { learningPathsKeys } from './learningPathsKeys';

export const useStartPath = () => {
  const queryClient = useQueryClient();
  return useMutation<StartResult, Error, number>({
    mutationFn: (skillId) => learningPathsApi.startPath(skillId),
    onSuccess: async (result, skillId) => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.userPaths }),
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.overview(result.path.id) }),
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.preview(skillId) }),
      ]);
    },
  });
};
