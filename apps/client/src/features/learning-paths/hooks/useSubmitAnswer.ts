import { useMutation, useQueryClient } from '@tanstack/react-query';
import { learningPathsApi } from '../api/learningPathsApi';
import type { Verdict } from '../schemas/quizSchemas';
import { learningPathsKeys } from './learningPathsKeys';

export type SubmitAnswerVariables = {
  pathId: number;
  taskId: number;
  optionId: string;
};

export const useSubmitAnswer = () => {
  const queryClient = useQueryClient();
  return useMutation<Verdict, Error, SubmitAnswerVariables>({
    mutationFn: ({ pathId, taskId, optionId }) =>
      learningPathsApi.submitAnswer(pathId, taskId, optionId),
    onSuccess: async (verdict, { pathId }) => {
      if (!verdict.correct) return;
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.overview(pathId) }),
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.userPaths }),
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.tasks(pathId) }),
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.progress(pathId) }),
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.taskOverviews(pathId) }),
        queryClient.invalidateQueries({ queryKey: learningPathsKeys.dashboard }),
      ]);
    },
  });
};
