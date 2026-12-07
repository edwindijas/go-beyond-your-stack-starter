import { useState } from 'react';
import type { FormEvent } from 'react';
import { useNavigate } from 'react-router';
import { ApiError } from '../api/authApi';
import { useAuth } from '../hooks/useAuth';
import { signUpSchema } from '../schemas/authSchemas';
import {
  StyledField,
  StyledFieldError,
  StyledFooter,
  StyledForm,
  StyledFormError,
  StyledHint,
  StyledInput,
  StyledLabel,
  StyledLink,
  StyledPage,
  StyledSubmitButton,
  StyledTitle,
} from './SignUpPage.styles';

const GENERIC_ERROR = 'Something went wrong. Please try again.';

type FieldName = 'first_name' | 'last_name' | 'username' | 'email' | 'password';
type FieldErrors = Partial<Record<FieldName, string>>;
type Values = Record<FieldName, string>;

const FIELDS: ReadonlyArray<{
  name: FieldName;
  label: string;
  type: string;
  autoComplete: string;
  optional?: boolean;
}> = [
  { name: 'first_name', label: 'First name', type: 'text', autoComplete: 'given-name' },
  { name: 'last_name', label: 'Last name', type: 'text', autoComplete: 'family-name' },
  {
    name: 'username',
    label: 'Username',
    type: 'text',
    autoComplete: 'username',
    optional: true,
  },
  { name: 'email', label: 'Email', type: 'email', autoComplete: 'email' },
  { name: 'password', label: 'Password', type: 'password', autoComplete: 'new-password' },
];

const isFieldName = (key: unknown): key is FieldName =>
  typeof key === 'string' && FIELDS.some((f) => f.name === key);

const toFormMessage = (err: unknown): string => {
  if (
    err instanceof ApiError &&
    !err.isNetworkError &&
    (err.status === 409 || err.status === 422)
  ) {
    return err.message || GENERIC_ERROR;
  }
  return GENERIC_ERROR;
};

/** Sign-up form at `/signup`. Navigates to `/` (replace) after success. */
export const SignUpPage = () => {
  const { signUp, signUpPending } = useAuth();
  const navigate = useNavigate();
  const [values, setValues] = useState<Values>({
    first_name: '',
    last_name: '',
    username: '',
    email: '',
    password: '',
  });
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setFormError(null);

    const result = signUpSchema.safeParse(values);
    if (!result.success) {
      const errors: FieldErrors = {};
      for (const issue of result.error.issues) {
        const key = issue.path[0];
        if (isFieldName(key) && errors[key] === undefined) {
          errors[key] = issue.message;
        }
      }
      setFieldErrors(errors);
      return;
    }
    setFieldErrors({});

    try {
      await signUp(result.data);
      void navigate('/', { replace: true });
    } catch (err) {
      setFormError(toFormMessage(err));
    }
  };

  return (
    <StyledPage>
      <StyledForm onSubmit={(e) => void handleSubmit(e)} noValidate aria-labelledby="signup-title">
        <StyledTitle id="signup-title">Create your account</StyledTitle>

        {formError !== null && <StyledFormError role="alert">{formError}</StyledFormError>}

        {FIELDS.map(({ name, label, type, autoComplete, optional }) => {
          const id = `signup-${name}`;
          const errorId = `${id}-error`;
          const error = fieldErrors[name];
          return (
            <StyledField key={name}>
              <StyledLabel htmlFor={id}>
                {label}
                {optional && <StyledHint> (optional)</StyledHint>}
              </StyledLabel>
              <StyledInput
                id={id}
                name={name}
                type={type}
                autoComplete={autoComplete}
                value={values[name]}
                onChange={(e) => setValues((prev) => ({ ...prev, [name]: e.target.value }))}
                aria-invalid={error !== undefined}
                aria-describedby={error !== undefined ? errorId : undefined}
              />
              {error !== undefined && <StyledFieldError id={errorId}>{error}</StyledFieldError>}
            </StyledField>
          );
        })}

        <StyledSubmitButton type="submit" disabled={signUpPending}>
          {signUpPending ? 'Creating account…' : 'Sign up'}
        </StyledSubmitButton>

        <StyledFooter>
          Already have an account? <StyledLink to="/signin">Sign in</StyledLink>
        </StyledFooter>
      </StyledForm>
    </StyledPage>
  );
};
