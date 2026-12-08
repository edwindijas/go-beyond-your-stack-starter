import { z } from 'zod';

const utf8Length = (value: string): number => new TextEncoder().encode(value).length;

const emailField = z
  .string()
  .trim()
  .toLowerCase()
  .min(1, 'Email is required')
  .max(255, 'Email is too long')
  .pipe(z.email('Enter a valid email'));

export const signInSchema = z.object({
  email: z
    .string()
    .trim()
    .toLowerCase()
    .min(1, 'Email is required')
    .pipe(z.email('Enter a valid email')),
  password: z.string().min(1, 'Password is required'),
});

// A username that is empty after trimming is treated as not provided.
const usernameField = z
  .string()
  .trim()
  .transform((value) => (value === '' ? undefined : value))
  .pipe(
    z
      .string()
      .regex(
        /^[A-Za-z0-9_.-]{3,100}$/,
        'Use 3 to 100 letters, digits, underscores, dots or hyphens',
      )
      .optional(),
  )
  .optional();

/** The password policy shared by sign-up and password change (matches the server). */
export const passwordPolicySchema = z
  .string()
  .refine((value) => utf8Length(value) >= 8, 'Password must be at least 8 characters')
  .refine((value) => utf8Length(value) <= 72, 'Password must be at most 72 bytes');

export const signUpSchema = z.object({
  first_name: z.string().trim().min(1, 'First name is required').max(100, 'First name is too long'),
  last_name: z.string().trim().min(1, 'Last name is required').max(100, 'Last name is too long'),
  username: usernameField,
  email: emailField,
  password: passwordPolicySchema,
});

export type SignInInput = z.input<typeof signInSchema>;
export type SignUpInput = z.input<typeof signUpSchema>;

export const userSchema = z.object({
  id: z.string(),
  first_name: z.string(),
  last_name: z.string(),
  username: z.string().nullable(),
  email: z.string(),
  is_active: z.boolean(),
  email_verified_at: z.string().nullable(),
  last_login_at: z.string().nullable(),
  created_at: z.string(),
  updated_at: z.string(),
});

export const authDataSchema = z.object({
  user: userSchema,
  access_token: z.string(),
  access_token_expires_at: z.string(),
  refresh_token: z.string(),
  refresh_token_expires_at: z.string(),
  token_type: z.string(),
});

export const envelopeSchema = z.object({
  success: z.boolean(),
  message: z.string(),
  data: z.unknown(),
});
