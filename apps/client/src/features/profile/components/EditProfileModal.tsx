import { useId, useState } from 'react';
import type { FormEvent } from 'react';

import { Modal } from '@/components/Modal';
import { useUpdateProfile } from '../hooks/useUpdateProfile';
import { editProfileSchema } from '../schemas/profileSchemas';
import type { EditProfileInput, Profile } from '../schemas/profileSchemas';
import {
  StyledButton,
  StyledField,
  StyledFieldError,
  StyledForm,
  StyledFormError,
  StyledInput,
  StyledLabel,
  StyledReadOnlyValue,
} from './EditProfileModal.styles';

type EditableProfile = Pick<Profile, 'first_name' | 'last_name' | 'email' | 'username'>;
type FieldName = keyof EditProfileInput;
type FieldErrors = Partial<Record<FieldName, string>>;

export interface EditProfileModalProps {
  open: boolean;
  profile: EditableProfile;
  onClose: () => void;
  /** Called with a message to announce after a successful save. */
  onSuccess: (message: string) => void;
}

const toValues = (profile: EditableProfile): EditProfileInput => ({
  first_name: profile.first_name,
  last_name: profile.last_name,
  username: profile.username ?? '',
});

const fields: { name: FieldName; label: string }[] = [
  { name: 'first_name', label: 'First name' },
  { name: 'last_name', label: 'Last name' },
  { name: 'username', label: 'Username' },
];

type FormProps = Omit<EditProfileModalProps, 'open'>;

// Mounted only while the modal is open, so state starts from the saved
// profile every time and Cancel/Escape discards input.
const EditProfileForm = ({ profile, onClose, onSuccess }: FormProps) => {
  const formId = useId();
  const initial = toValues(profile);
  const [values, setValues] = useState<EditProfileInput>(initial);
  const [errors, setErrors] = useState<FieldErrors>({});
  const update = useUpdateProfile();

  const dirty = fields.some(({ name }) => values[name] !== initial[name]);

  const handleChange = (name: FieldName, value: string) => {
    setValues((current) => ({ ...current, [name]: value }));
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const result = editProfileSchema.safeParse(values);
    if (!result.success) {
      const next: FieldErrors = {};
      for (const issue of result.error.issues) {
        const name = issue.path[0] as FieldName;
        next[name] ??= issue.message;
      }
      setErrors(next);
      return;
    }
    setErrors({});
    update.mutate(result.data, {
      onSuccess: () => {
        onSuccess('Profile updated.');
        onClose();
      },
    });
  };

  return (
    <Modal
      open
      title="Edit profile"
      onClose={onClose}
      dismissOnBackdrop={!dirty}
      footer={
        <>
          <StyledButton type="button" $variant="secondary" onClick={onClose}>
            Cancel
          </StyledButton>
          <StyledButton type="submit" form={formId} $variant="primary" disabled={update.isPending}>
            {update.isPending ? 'Saving…' : 'Save'}
          </StyledButton>
        </>
      }
    >
      <StyledForm id={formId} onSubmit={handleSubmit} noValidate>
        {fields.map(({ name, label }) => {
          const inputId = `${formId}-${name}`;
          const error = errors[name];
          return (
            <StyledField key={name}>
              <StyledLabel htmlFor={inputId}>{label}</StyledLabel>
              <StyledInput
                id={inputId}
                name={name}
                value={values[name]}
                onChange={(event) => handleChange(name, event.target.value)}
                aria-invalid={error ? true : undefined}
                aria-describedby={error ? `${inputId}-error` : undefined}
              />
              {error ? <StyledFieldError id={`${inputId}-error`}>{error}</StyledFieldError> : null}
            </StyledField>
          );
        })}
        <StyledField>
          <StyledLabel as="span">Email</StyledLabel>
          <StyledReadOnlyValue>{profile.email}</StyledReadOnlyValue>
        </StyledField>
        {update.isError ? (
          <StyledFormError role="alert">{update.error.message}</StyledFormError>
        ) : null}
      </StyledForm>
    </Modal>
  );
};

export const EditProfileModal = ({ open, ...rest }: EditProfileModalProps) =>
  open ? <EditProfileForm {...rest} /> : null;
