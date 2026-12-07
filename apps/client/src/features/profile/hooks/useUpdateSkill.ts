import { useMutation, useQueryClient } from '@tanstack/react-query';

import { profileApi } from '../api/profileApi';
import type { UpdateSkillInput, UserSkillEntry } from '../schemas/profileSchemas';
import { profileKeys } from './profileKeys';

export interface UpdateSkillVariables {
  id: string;
  input: UpdateSkillInput;
}

export const useUpdateSkill = () => {
  const queryClient = useQueryClient();
  return useMutation<UserSkillEntry, Error, UpdateSkillVariables>({
    mutationFn: ({ id, input }) => profileApi.updateSkill(id, input),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: profileKeys.profile });
    },
  });
};
