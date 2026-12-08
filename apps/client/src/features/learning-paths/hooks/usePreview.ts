import { useQuery } from '@tanstack/react-query';
import { learningPathsApi } from '../api/learningPathsApi';
import type { Overview } from '../schemas/overviewSchemas';
import { learningPathsKeys } from './learningPathsKeys';

export const usePreview = (skillId: number | null) =>
  useQuery<Overview, Error>({
    queryKey: learningPathsKeys.preview(skillId ?? 0),
    queryFn: () => learningPathsApi.getPreview(skillId as number),
    enabled: skillId !== null,
    retry: false,
  });
