import { useQuery } from '@tanstack/react-query';
import { learningPathsApi } from '../api/learningPathsApi';
import type { Question } from '../schemas/quizSchemas';
import { learningPathsKeys } from './learningPathsKeys';

export const useQuestion = (pathId: number | null, taskId: number | null, language?: string) =>
  useQuery<Question, Error>({
    queryKey: learningPathsKeys.question(pathId ?? 0, taskId ?? 0, language),
    queryFn: () =>
      language
        ? learningPathsApi.getQuestion(pathId as number, taskId as number, language)
        : learningPathsApi.getQuestion(pathId as number, taskId as number),
    enabled: pathId !== null && taskId !== null,
    retry: false,
  });
