import { useMutation, useQueryClient } from '@tanstack/react-query';

import { profileApi } from '../api/profileApi';
import type { AddSkillInput, UserSkillEntry } from '../schemas/profileSchemas';
import { profileKeys } from './profileKeys';

export const useAddSkill = () => {
  const queryClient = useQueryClient();
  return useMutation<UserSkillEntry, Error, AddSkillInput>({
    mutationFn: profileApi.addSkill,
    onSuccess: async () => {
      // The available list is under the profile key prefix, so one call covers both.
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: profileKeys.profile }),
        queryClient.invalidateQueries({ queryKey: profileKeys.availableSkills }),
      ]);
    },
  });
};
