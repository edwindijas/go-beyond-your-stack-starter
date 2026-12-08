import { useQuery } from '@tanstack/react-query';
import { skillGapApi } from '../api/skillGapApi';
import type { TargetSkill } from '../schemas/skillGapSchemas';
import { skillGapKeys } from './skillGapKeys';

export const useTargetSkills = () =>
  useQuery<TargetSkill[], Error>({
    queryKey: skillGapKeys.targetSkills,
    queryFn: skillGapApi.listTargetSkills,
    retry: false,
  });
