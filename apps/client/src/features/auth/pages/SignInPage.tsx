import { useState } from 'react';
import type { FormEvent } from 'react';
import { useNavigate } from 'react-router';
import { ApiError } from '../api/authApi';
import { useAuth } from '../hooks/useAuth';
import { signInSchema } from '../schemas/authSchemas';
import {
  StyledField,
  StyledFieldError,
  StyledFooter,
  StyledForm,
  StyledFormError,
  StyledInput,
  StyledLabel,
  StyledLink,
  StyledPage,
  StyledSubmitButton,
  StyledTitle,
} from './SignInPage.styles';

type FieldName = 'email' | 'password';
type FieldErrors = Partial<Record<FieldName, string>>;

const GENERIC_ERROR = 'Something went wrong. Please try again.';

const toFormError = (err: unknown): string => {
  if (
    err instanceof ApiError &&
    !err.isNetworkError &&
    (err.status === 401 || err.status === 422)
  ) {
    return err.message || GENERIC_ERROR;
  }
  return GENERIC_ERROR;
};

/** Sign-in form. Owns the post-success navigation to `/`. */
export const SignInPage = () => {
  const { signIn, signInPending } = useAuth();
  const navigate = useNavigate();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>): Promise<void> => {
    event.preventDefault();
    if (signInPending) return;
    setFormError(null);

    const parsed = signInSchema.safeParse({ email, password });
    if (!parsed.success) {
      const errors: FieldErrors = {};
      for (const issue of parsed.error.issues) {
        const key = issue.path[0];
        if ((key === 'email' || key === 'password') && !errors[key]) {
          errors[key] = issue.message;
        }
      }
      setFieldErrors(errors);
      return;
    }
    setFieldErrors({});

    try {
      await signIn(parsed.data);
      await navigate('/', { replace: true });
    } catch (err) {
      setFormError(toFormError(err));
    }
  };

  return (
    <StyledPage>
      <StyledForm onSubmit={(e) => void handleSubmit(e)} noValidate aria-labelledby="signin-title">
        <StyledTitle id="signin-title">Sign in</StyledTitle>

        {formError && <StyledFormError role="alert">{formError}</StyledFormError>}

        <StyledField>
          <StyledLabel htmlFor="signin-email">Email</StyledLabel>
          <StyledInput
            id="signin-email"
            name="email"
            type="email"
            autoComplete="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            aria-invalid={fieldErrors.email ? 'true' : undefined}
            aria-describedby={fieldErrors.email ? 'signin-email-error' : undefined}
          />
          {fieldErrors.email && (
            <StyledFieldError id="signin-email-error">{fieldErrors.email}</StyledFieldError>
          )}
        </StyledField>

        <StyledField>
          <StyledLabel htmlFor="signin-password">Password</StyledLabel>
          <StyledInput
            id="signin-password"
            name="password"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            aria-invalid={fieldErrors.password ? 'true' : undefined}
            aria-describedby={fieldErrors.password ? 'signin-password-error' : undefined}
          />
          {fieldErrors.password && (
            <StyledFieldError id="signin-password-error">{fieldErrors.password}</StyledFieldError>
          )}
        </StyledField>

        <StyledSubmitButton type="submit" disabled={signInPending}>
          {signInPending ? 'Signing in…' : 'Sign in'}
        </StyledSubmitButton>

        <StyledFooter>
          No account yet? <StyledLink to="/signup">Create one</StyledLink>
        </StyledFooter>
      </StyledForm>
    </StyledPage>
  );
};
