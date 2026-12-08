import { z } from 'zod';
import { passwordPolicySchema } from '@/features/auth';

export const changePasswordSchema = z
  .object({
    current_password: z.string().min(1, 'Current password is required'),
    new_password: z.string().min(1, 'New password is required').pipe(passwordPolicySchema),
    confirm_password: z.string().min(1, 'Confirm your new password'),
  })
  .superRefine((values, ctx) => {
    if (values.confirm_password && values.new_password !== values.confirm_password) {
      ctx.addIssue({
        code: 'custom',
        path: ['confirm_password'],
        message: 'Passwords do not match',
      });
    }
    if (values.new_password && values.new_password === values.current_password) {
      ctx.addIssue({
        code: 'custom',
        path: ['new_password'],
        message: 'New password must be different from the current password',
      });
    }
  });

export type ChangePasswordInput = z.input<typeof changePasswordSchema>;
export type ChangePasswordFieldName = keyof ChangePasswordInput;
