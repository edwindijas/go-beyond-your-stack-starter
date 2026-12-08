import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { changePasswordSchema } from '../changePasswordSchema';

const issuesFor = (values: Record<string, string>): Record<string, string> => {
  const result = changePasswordSchema.safeParse(values);
  if (result.success) return {};
  const out: Record<string, string> = {};
  for (const issue of result.error.issues) out[String(issue.path[0])] ??= issue.message;
  return out;
};

const valid = {
  current_password: 'old password',
  new_password: 'new password 1',
  confirm_password: 'new password 1',
};

describe('changePasswordSchema', () => {
  it('accepts matching, policy-conforming values', () => {
    expect(changePasswordSchema.safeParse(valid).success).toBe(true);
  });

  it('requires every field', () => {
    expect(issuesFor({ current_password: '', new_password: '', confirm_password: '' })).toEqual({
      current_password: 'Current password is required',
      new_password: 'New password is required',
      confirm_password: 'Confirm your new password',
    });
  });

  it('applies the password policy to the new password', () => {
    expect(issuesFor({ ...valid, new_password: 'short', confirm_password: 'short' })).toEqual({
      new_password: 'Password must be at least 8 characters',
    });
    const long = 'x'.repeat(73);
    expect(issuesFor({ ...valid, new_password: long, confirm_password: long })).toEqual({
      new_password: 'Password must be at most 72 bytes',
    });
  });

  it('requires the confirmation to match', () => {
    expect(issuesFor({ ...valid, confirm_password: 'something else' })).toEqual({
      confirm_password: 'Passwords do not match',
    });
  });

  it('rejects a new password equal to the current one', () => {
    expect(issuesFor({ ...valid, current_password: valid.new_password })).toEqual({
      new_password: 'New password must be different from the current password',
    });
  });

  it('property: matching passwords of 8 to 72 bytes that differ from the current one are valid', () => {
    fc.assert(
      fc.property(
        fc.stringMatching(/^[a-zA-Z0-9!@#]{8,72}$/),
        fc.stringMatching(/^[a-zA-Z0-9!@#]{1,72}$/),
        (next, current) => {
          fc.pre(next !== current);
          expect(
            changePasswordSchema.safeParse({
              current_password: current,
              new_password: next,
              confirm_password: next,
            }).success,
          ).toBe(true);
        },
      ),
    );
  });
});
