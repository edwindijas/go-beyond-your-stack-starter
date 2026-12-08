import { useMutation, useQueryClient } from '@tanstack/react-query';
import { ApiError } from '@/features/auth';
import { learningPathsApi } from '../api/learningPathsApi';
import type { SubmissionRequest, SubmissionResponse } from '../schemas/taskSchemas';
import { learningPathsKeys } from './learningPathsKeys';

export type SubmitCodeVariables = {
  pathId: number;
  taskId: number;
} & SubmissionRequest;

export const useSubmitCode = () => {
  const queryClient = useQueryClient();
  return useMutation<SubmissionResponse, Error, SubmitCodeVariables>({
    mutationFn: ({ pathId, taskId, language, code }) =>
      learningPathsApi.submitCode(pathId, taskId, { language, code }),
    onSuccess: (_data, { pathId, taskId }) =>
      queryClient.invalidateQueries({
        queryKey: learningPathsKeys.latestSubmission(pathId, taskId),
      }),
    onError: (error, { pathId }) => {
      // A 403 means the task is locked: refresh access so the page shows the locked state.
      if (error instanceof ApiError && error.status === 403) {
        return queryClient.invalidateQueries({ queryKey: learningPathsKeys.taskOverviews(pathId) });
      }
    },
  });
};
