import { describe, expect, it } from 'vitest';
import { signInSchema, signUpSchema } from './authSchemas';

const fieldMessages = (result: {
  success: boolean;
  error?: { issues: { path: PropertyKey[]; message: string }[] };
}): Record<string, string[]> => {
  const out: Record<string, string[]> = {};
  for (const issue of result.error?.issues ?? []) {
    const key = String(issue.path[0]);
    (out[key] ??= []).push(issue.message);
  }
  return out;
};

describe('signInSchema', () => {
  it('accepts a valid email and password', () => {
    expect(signInSchema.safeParse({ email: 'a@b.co', password: 'x' }).success).toBe(true);
  });

  it('rejects an empty email with a plain-language message', () => {
    const result = signInSchema.safeParse({ email: '', password: 'secret' });
    expect(result.success).toBe(false);
    expect(fieldMessages(result).email).toEqual(['Email is required']);
  });

  it('rejects an empty password with a plain-language message', () => {
    const result = signInSchema.safeParse({ email: 'a@b.co', password: '' });
    expect(result.success).toBe(false);
    expect(fieldMessages(result).password).toEqual(['Password is required']);
  });

  it('rejects an invalid email with a plain-language message', () => {
    const result = signInSchema.safeParse({ email: 'not-an-email', password: 'secret' });
    expect(result.success).toBe(false);
    expect(fieldMessages(result).email).toEqual(['Enter a valid email']);
  });

  it('reports each failing field separately', () => {
    const messages = fieldMessages(signInSchema.safeParse({ email: '', password: '' }));
    expect(Object.keys(messages).sort()).toEqual(['email', 'password']);
  });
});

describe('signUpSchema per-field messages', () => {
  it('gives a non-empty message for each failing field', () => {
    const result = signUpSchema.safeParse({
      first_name: '',
      last_name: '',
      username: 'a!',
      email: 'bad',
      password: 'short',
    });
    expect(result.success).toBe(false);
    const messages = fieldMessages(result);
    for (const field of ['first_name', 'last_name', 'username', 'email', 'password']) {
      expect(messages[field], field).toBeDefined();
      for (const message of messages[field]) {
        expect(message.trim().length).toBeGreaterThan(0);
      }
    }
  });
});
