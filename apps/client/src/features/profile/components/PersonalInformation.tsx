import { useState } from 'react';
import type { FormEvent } from 'react';
import { Button } from '@/components/Button';
import { TextField } from '@/components/TextField';
import { ApiError } from '@/features/auth';
import { useUpdateProfile } from '../hooks/useUpdateProfile';
import { editProfileSchema } from '../schemas/profileSchemas';
import type { EditProfileInput, Profile } from '../schemas/profileSchemas';
import {
  StyledActions,
  StyledFieldGrid,
  StyledForm,
  StyledFormError,
  StyledHeader,
  StyledHeading,
  StyledList,
  StyledRow,
  StyledSection,
  StyledTerm,
  StyledValue,
} from './PersonalInformation.styles';

type PersonalProfile = Pick<Profile, 'first_name' | 'last_name' | 'email' | 'username'>;
type FieldName = keyof EditProfileInput;
type FieldErrors = Partial<Record<FieldName, string>>;

export interface PersonalInformationProps {
  profile: PersonalProfile;
  /** Called with a message to announce after a successful save. */
  onSuccess: (message: string) => void;
}

const toValues = (profile: PersonalProfile): EditProfileInput => ({
  first_name: profile.first_name,
  last_name: profile.last_name,
  username: profile.username ?? '',
});

export const PersonalInformation = ({ profile, onSuccess }: PersonalInformationProps) => {
  const [editing, setEditing] = useState(false);
  const rows: { label: string; value: string | null }[] = [
    { label: 'First Name', value: profile.first_name },
    { label: 'Last Name', value: profile.last_name },
    { label: 'Email Address', value: profile.email },
    { label: 'Username', value: profile.username },
  ];

  return (
    <StyledSection id="personal-information" aria-labelledby="personal-information-heading">
      <StyledHeader>
        <StyledHeading id="personal-information-heading">Personal Information</StyledHeading>
        {editing ? null : <Button onClick={() => setEditing(true)}>Edit</Button>}
      </StyledHeader>
      {editing ? (
        <PersonalInformationForm
          profile={profile}
          onCancel={() => setEditing(false)}
          onSaved={() => {
            setEditing(false);
            onSuccess('Profile updated.');
          }}
        />
      ) : (
        <StyledList>
          {rows.map(({ label, value }) => (
            <StyledRow key={label}>
              <StyledTerm>{label}</StyledTerm>
              <StyledValue $placeholder={!value}>{value || 'Not set'}</StyledValue>
            </StyledRow>
          ))}
        </StyledList>
      )}
    </StyledSection>
  );
};

interface FormProps {
  profile: PersonalProfile;
  onCancel: () => void;
  onSaved: () => void;
}

// Mounted only while editing, so the fields start from the saved profile and Cancel discards input.
const PersonalInformationForm = ({ profile, onCancel, onSaved }: FormProps) => {
  const [values, setValues] = useState<EditProfileInput>(toValues(profile));
  const [errors, setErrors] = useState<FieldErrors>({});
  const update = useUpdateProfile();

  const setField = (name: FieldName, value: string) => {
    setValues((current) => ({ ...current, [name]: value }));
    setErrors((current) => ({ ...current, [name]: undefined }));
    if (update.isError) update.reset();
  };

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (update.isPending) return;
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
      onSuccess: onSaved,
      onError: (error) => {
        // 409 means the username belongs to another account.
        if (error instanceof ApiError && error.status === 409) {
          setErrors({ username: error.message });
        }
      },
    });
  };

  const usernameTaken = Boolean(errors.username) && update.isError;
  const formError = update.isError && !usernameTaken ? update.error.message : null;

  return (
    <StyledForm onSubmit={handleSubmit} noValidate aria-label="Edit personal information">
      <StyledFieldGrid>
        <TextField
          label="First Name"
          name="first_name"
          autoComplete="given-name"
          value={values.first_name}
          error={errors.first_name}
          onChange={(event) => setField('first_name', event.target.value)}
        />
        <TextField
          label="Last Name"
          name="last_name"
          autoComplete="family-name"
          value={values.last_name}
          error={errors.last_name}
          onChange={(event) => setField('last_name', event.target.value)}
        />
        <TextField
          label="Email Address"
          name="email"
          type="email"
          value={profile.email}
          readOnly
          hint="Your email is your sign-in name and cannot be changed here."
        />
        <TextField
          label="Username"
          name="username"
          autoComplete="username"
          value={values.username}
          error={errors.username}
          onChange={(event) => setField('username', event.target.value)}
        />
      </StyledFieldGrid>
      {formError ? <StyledFormError role="alert">{formError}</StyledFormError> : null}
      <StyledActions>
        <Button onClick={onCancel} disabled={update.isPending}>
          Cancel
        </Button>
        <Button type="submit" variant="primary" disabled={update.isPending}>
          {update.isPending ? 'Saving…' : 'Save changes'}
        </Button>
      </StyledActions>
    </StyledForm>
  );
};
