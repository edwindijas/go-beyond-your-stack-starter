import { useQuery } from '@tanstack/react-query';

import { profileApi } from '../api/profileApi';
import type { Profile } from '../schemas/profileSchemas';
import { profileKeys } from './profileKeys';

export const useProfile = () =>
  useQuery<Profile, Error>({
    queryKey: profileKeys.profile,
    queryFn: profileApi.getProfile,
    retry: false,
  });
