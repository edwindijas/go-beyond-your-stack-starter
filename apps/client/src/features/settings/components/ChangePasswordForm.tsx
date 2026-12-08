import { useState } from 'react';
import type { FormEvent } from 'react';
import { Button } from '@/components/Button';
import { ApiError } from '@/features/auth';
import { useChangePassword } from '../hooks/useChangePassword';
import { changePasswordSchema } from '../schemas/changePasswordSchema';
import type { ChangePasswordFieldName, ChangePasswordInput } from '../schemas/changePasswordSchema';
import { StyledActions, StyledForm, StyledFormError } from './ChangePasswordForm.styles';
import { PasswordField } from './PasswordField';

// Message the server sends when the current password does not match.
const CURRENT_PASSWORD_REJECTED = 'Current password is incorrect';

type FieldErrors = Partial<Record<ChangePasswordFieldName, string>>;

const EMPTY: ChangePasswordInput = { current_password: '', new_password: '', confirm_password: '' };

export interface ChangePasswordFormProps {
  /** Called with a message to announce after the password was changed. */
  onSuccess: (message: string) => void;
}

export const ChangePasswordForm = ({ onSuccess }: ChangePasswordFormProps) => {
  const [values, setValues] = useState<ChangePasswordInput>(EMPTY);
  const [errors, setErrors] = useState<FieldErrors>({});
  const change = useChangePassword();

  const setField = (name: ChangePasswordFieldName, value: string) => {
    setValues((current) => ({ ...current, [name]: value }));
    setErrors((current) => ({ ...current, [name]: undefined }));
    if (change.isError) change.reset();
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (change.isPending) return;
    const result = changePasswordSchema.safeParse(values);
    if (!result.success) {
      const next: FieldErrors = {};
      for (const issue of result.error.issues) {
        const name = issue.path[0] as ChangePasswordFieldName;
        next[name] ??= issue.message;
      }
      setErrors(next);
      return;
    }
    setErrors({});
    change.mutate(
      { current_password: result.data.current_password, new_password: result.data.new_password },
      {
        onSuccess: () => {
          setValues(EMPTY);
          onSuccess('Password updated.');
        },
        onError: (error) => {
          // 422 is the server rejecting the current password or the new password policy.
          if (error instanceof ApiError && error.status === 422) {
            const target: ChangePasswordFieldName =
              error.message === CURRENT_PASSWORD_REJECTED ? 'current_password' : 'new_password';
            setErrors({ [target]: error.message });
          }
        },
      },
    );
  };

  const showFormError = change.isError && Object.values(errors).every((message) => !message);

  return (
    <StyledForm onSubmit={handleSubmit} noValidate aria-label="Change password">
      <PasswordField
        label="Current Password"
        name="current_password"
        autoComplete="current-password"
        value={values.current_password}
        error={errors.current_password}
        onChange={(event) => setField('current_password', event.target.value)}
      />
      <PasswordField
        label="New Password"
        name="new_password"
        autoComplete="new-password"
        hint="Use 8 characters or more."
        value={values.new_password}
        error={errors.new_password}
        onChange={(event) => setField('new_password', event.target.value)}
      />
      <PasswordField
        label="Confirm New Password"
        name="confirm_password"
        autoComplete="new-password"
        value={values.confirm_password}
        error={errors.confirm_password}
        onChange={(event) => setField('confirm_password', event.target.value)}
      />
      {showFormError ? (
        <StyledFormError role="alert">{change.error.message}</StyledFormError>
      ) : null}
      <StyledActions>
        <Button type="submit" variant="primary" disabled={change.isPending}>
          {change.isPending ? 'Updating…' : 'Update password'}
        </Button>
      </StyledActions>
    </StyledForm>
  );
};
