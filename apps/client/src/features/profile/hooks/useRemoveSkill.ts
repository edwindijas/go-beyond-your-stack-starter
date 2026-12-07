import { useMutation, useQueryClient } from '@tanstack/react-query';

import { profileApi } from '../api/profileApi';
import { profileKeys } from './profileKeys';

export const useRemoveSkill = () => {
  const queryClient = useQueryClient();
  return useMutation<void, Error, string>({
    mutationFn: (id) => profileApi.removeSkill(id),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: profileKeys.profile }),
        queryClient.invalidateQueries({ queryKey: profileKeys.availableSkills }),
      ]);
    },
  });
};
