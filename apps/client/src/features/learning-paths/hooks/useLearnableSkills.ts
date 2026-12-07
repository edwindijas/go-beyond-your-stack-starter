import { useQuery } from '@tanstack/react-query';
import { learningPathsApi } from '../api/learningPathsApi';
import type { LearnableSkill } from '../schemas/learningPathsSchemas';
import { learningPathsKeys } from './learningPathsKeys';

export const useLearnableSkills = () =>
  useQuery<LearnableSkill[], Error>({
    queryKey: learningPathsKeys.skills,
    queryFn: learningPathsApi.listSkills,
    retry: false,
  });
