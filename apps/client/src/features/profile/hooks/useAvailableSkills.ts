import { useQuery } from '@tanstack/react-query';

import { profileApi } from '../api/profileApi';
import type { AvailableSkill } from '../schemas/profileSchemas';
import { profileKeys } from './profileKeys';

export const useAvailableSkills = (options: { enabled?: boolean } = {}) =>
  useQuery<AvailableSkill[], Error>({
    queryKey: profileKeys.availableSkills,
    queryFn: profileApi.listAvailableSkills,
    enabled: options.enabled ?? true,
    retry: false,
  });
