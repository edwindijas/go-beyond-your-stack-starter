import { useQuery } from '@tanstack/react-query';
import { learningPathsApi } from '../api/learningPathsApi';
import type { LatestSubmissionResponse } from '../schemas/taskSchemas';
import { learningPathsKeys } from './learningPathsKeys';

/** Latest stored submission. `data` is `null` when there is no draft (404). */
export const useLatestSubmission = (pathId: number | null, taskId: number | null) =>
  useQuery<LatestSubmissionResponse | null, Error>({
    queryKey: learningPathsKeys.latestSubmission(pathId ?? 0, taskId ?? 0),
    queryFn: () => learningPathsApi.getLatestSubmission(pathId as number, taskId as number),
    enabled: pathId !== null && taskId !== null,
    retry: false,
  });
