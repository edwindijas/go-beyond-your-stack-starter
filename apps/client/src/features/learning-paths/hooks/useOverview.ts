import { useQuery } from '@tanstack/react-query';
import { learningPathsApi } from '../api/learningPathsApi';
import type { Overview } from '../schemas/overviewSchemas';
import { learningPathsKeys } from './learningPathsKeys';

export const useOverview = (pathId: number | null) =>
  useQuery<Overview, Error>({
    queryKey: learningPathsKeys.overview(pathId ?? 0),
    queryFn: () => learningPathsApi.getOverview(pathId as number),
    enabled: pathId !== null,
    retry: false,
  });
