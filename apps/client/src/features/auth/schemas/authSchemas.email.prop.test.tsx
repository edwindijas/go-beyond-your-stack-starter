import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { signUpSchema } from './authSchemas';

const base = {
  first_name: 'Ada',
  last_name: 'Lovelace',
  password: 'password123',
};

const DOMAIN = 'example.com';
// "@" + DOMAIN
const SUFFIX_LENGTH = DOMAIN.length + 1;

const alnum = fc.constantFrom(
  ...'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789'.split(''),
);
const padding = fc.stringMatching(/^[ \t\n]{0,5}$/);

const emailWithLength = (length: number) =>
  fc
    .array(alnum, { minLength: length - SUFFIX_LENGTH, maxLength: length - SUFFIX_LENGTH })
    .map((chars) => `${chars.join('')}@${DOMAIN}`);

const emailErrors = (email: string) => {
  const result = signUpSchema.safeParse({ ...base, email });
  return result.success ? null : result.error.issues.filter((i) => i.path[0] === 'email');
};

describe('Property 10: email validity and length boundary', () => {
  it('accepts valid addresses of at most 255 characters after trim and lower-casing', () => {
    // **Validates: Requirements 5.5**
    fc.assert(
      fc.property(
        fc.integer({ min: SUFFIX_LENGTH + 1, max: 255 }).chain(emailWithLength),
        padding,
        padding,
        (email, left, right) => {
          const result = signUpSchema.safeParse({ ...base, email: `${left}${email}${right}` });
          expect(result.success).toBe(true);
          if (result.success) expect(result.data.email).toBe(email.toLowerCase());
        },
      ),
      { numRuns: 200 },
    );
  });

  it('rejects valid-looking addresses longer than 255 characters with an email error', () => {
    // **Validates: Requirements 5.5**
    fc.assert(
      fc.property(
        fc.integer({ min: 256, max: 400 }).chain(emailWithLength),
        padding,
        padding,
        (email, left, right) => {
          const errors = emailErrors(`${left}${email}${right}`);
          expect(errors).not.toBeNull();
          expect(errors!.length).toBeGreaterThan(0);
        },
      ),
      { numRuns: 200 },
    );
  });

  it('hits the 255/256 boundary exactly', () => {
    // **Validates: Requirements 5.5**
    fc.assert(
      fc.property(fc.constantFrom(255, 256), (length) =>
        fc.assert(
          fc.property(emailWithLength(length), (email) => {
            expect(emailErrors(email) === null).toBe(length === 255);
          }),
          { numRuns: 5 },
        ),
      ),
      { numRuns: 100 },
    );
  });

  it('rejects syntactically invalid strings with an email error', () => {
    // **Validates: Requirements 5.5**
    const word = fc.stringMatching(/^[a-z0-9]{1,20}$/);
    const invalid = fc.oneof(
      fc.constant(''),
      padding,
      word, // no "@"
      word.map((w) => `${w}@`), // no domain
      word.map((w) => `@${w}.com`), // no local part
      fc.tuple(word, word, word).map(([a, b, c]) => `${a}@${b}@${c}.com`), // two "@"
      fc.tuple(word, word).map(([a, b]) => `${a} ${b}@example.com`), // inner space
    );
    fc.assert(
      fc.property(invalid, (email) => {
        const errors = emailErrors(email);
        expect(errors).not.toBeNull();
        expect(errors!.length).toBeGreaterThan(0);
      }),
      { numRuns: 200 },
    );
  });
});
