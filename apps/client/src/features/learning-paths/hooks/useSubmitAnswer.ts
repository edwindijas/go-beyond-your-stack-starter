import { useMutation, useQueryClient } from '@tanstack/react-query';
import { ApiError } from '@/features/auth';
import { learningPathsApi } from '../api/learningPathsApi';
import type { Verdict } from '../schemas/quizSchemas';
import { learningPathsKeys } from './learningPathsKeys';

export type SubmitAnswerVariables = {
  pathId: number;
  taskId: number;
  optionId: string;
  language?: string;
};

export const useSubmitAnswer = () => {
  const queryClient = useQueryClient();
  return useMutation<Verdict, Error, SubmitAnswerVariables>({
    mutationFn: ({ pathId, taskId, optionId, language }) =>
      language
        ? learningPathsApi.submitAnswer(pathId, taskId, optionId, language)
        : learningPathsApi.submitAnswer(pathId, taskId, optionId),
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
    onError: (error, { pathId }) => {
      // A 403 means the task is locked: refresh access so the page shows the locked state.
      if (error instanceof ApiError && error.status === 403) {
        return queryClient.invalidateQueries({ queryKey: learningPathsKeys.taskOverviews(pathId) });
      }
    },
  });
};
