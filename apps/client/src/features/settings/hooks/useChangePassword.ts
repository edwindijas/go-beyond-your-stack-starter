import { useMutation } from '@tanstack/react-query';
import { authApi } from '@/features/auth';

export interface ChangePasswordVariables {
  current_password: string;
  new_password: string;
}

export const useChangePassword = () =>
  useMutation<void, Error, ChangePasswordVariables>({
    mutationFn: (variables) => authApi.changePassword(variables),
  });
