import { useQuery } from '@tanstack/react-query';
import { learningPathsApi } from '../api/learningPathsApi';
import type { UserSkill } from '../schemas/learningPathsSchemas';
import { learningPathsKeys } from './learningPathsKeys';

export const useUserSkills = () =>
  useQuery<UserSkill[], Error>({
    queryKey: learningPathsKeys.userSkills,
    queryFn: learningPathsApi.listUserSkills,
    retry: false,
  });
