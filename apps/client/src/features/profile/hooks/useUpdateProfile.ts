import { useMutation, useQueryClient } from '@tanstack/react-query';

import { authKeys } from '@/features/auth';
import { profileApi } from '../api/profileApi';
import type { EditProfileValues, Profile } from '../schemas/profileSchemas';
import { profileKeys } from './profileKeys';

export const useUpdateProfile = () => {
  const queryClient = useQueryClient();
  return useMutation<Profile, Error, EditProfileValues>({
    mutationFn: profileApi.updateProfile,
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: profileKeys.profile }),
        queryClient.invalidateQueries({ queryKey: authKeys.me }),
      ]);
    },
  });
};
