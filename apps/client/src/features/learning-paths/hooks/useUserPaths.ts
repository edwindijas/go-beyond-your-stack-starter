import { useQuery } from '@tanstack/react-query';
import { learningPathsApi } from '../api/learningPathsApi';
import type { UserPath } from '../schemas/learningPathsSchemas';
import { learningPathsKeys } from './learningPathsKeys';

export const useUserPaths = () =>
  useQuery<UserPath[], Error>({
    queryKey: learningPathsKeys.userPaths,
    queryFn: learningPathsApi.listUserPaths,
    retry: false,
  });
