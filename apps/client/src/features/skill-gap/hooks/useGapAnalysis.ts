import { queryOptions, useQuery } from '@tanstack/react-query';
import { skillGapApi } from '../api/skillGapApi';
import type { GapAnalysis } from '../schemas/skillGapSchemas';
import { skillGapKeys } from './skillGapKeys';

/**
 * The analysis depends on skills edited on other pages, so it is always stale
 * and refetched whenever the page mounts.
 */
export const gapAnalysisOptions = (targetSkillId: number | undefined) =>
  queryOptions<GapAnalysis, Error>({
    queryKey: skillGapKeys.analysis(targetSkillId),
    queryFn: () => skillGapApi.getGapAnalysis(targetSkillId as number),
    enabled: targetSkillId !== undefined,
    staleTime: 0,
    refetchOnMount: 'always',
    retry: false,
  });

export const useGapAnalysis = (targetSkillId: number | undefined) =>
  useQuery(gapAnalysisOptions(targetSkillId));
