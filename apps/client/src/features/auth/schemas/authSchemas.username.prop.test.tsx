import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { signUpSchema } from './authSchemas';

const VALID_USERNAME = /^[A-Za-z0-9_.-]{3,100}$/;
const CHARSET = 'abcXYZ019_.-';

const base = {
  first_name: 'Ada',
  last_name: 'Lovelace',
  email: 'ada@example.com',
  password: 'password123',
};

const parse = (username: string) => signUpSchema.safeParse({ ...base, username });

const padding = fc.constantFrom('', ' ', '\t', '\n  ');

const usernameCandidates = fc.oneof(
  fc.string({ maxLength: 120 }),
  fc.string({ unit: fc.constantFrom(...CHARSET.split('')), minLength: 0, maxLength: 110 }),
  fc.string({ unit: fc.constantFrom(...CHARSET.split(''), ' ', '@', 'é', '/'), maxLength: 110 }),
  fc.integer({ min: 0, max: 105 }).map((n) => 'a'.repeat(n)),
  fc
    .tuple(
      padding,
      fc.string({ unit: fc.constantFrom(...CHARSET.split('')), maxLength: 110 }),
      padding,
    )
    .map(([l, s, r]) => `${l}${s}${r}`),
);

describe('Property 11: Username character-class and length boundary', () => {
  /**
   * **Validates: Requirements 5.6, 5.7**
   */
  it('accepts a username iff the trimmed value is empty or matches the allowed pattern', () => {
    fc.assert(
      fc.property(usernameCandidates, (input) => {
        const trimmed = input.trim();
        const result = parse(input);

        if (trimmed === '') {
          expect(result.success).toBe(true);
          if (result.success) expect(result.data.username).toBeUndefined();
        } else if (VALID_USERNAME.test(trimmed)) {
          expect(result.success).toBe(true);
          if (result.success) expect(result.data.username).toBe(trimmed);
        } else {
          expect(result.success).toBe(false);
          if (!result.success) {
            expect(result.error.issues.some((i) => i.path[0] === 'username')).toBe(true);
          }
        }
      }),
      { numRuns: 200 },
    );
  });

  it('enforces the 3 and 100 character boundaries', () => {
    for (const [n, ok] of [
      [2, false],
      [3, true],
      [100, true],
      [101, false],
    ] as const) {
      expect(parse('a'.repeat(n)).success).toBe(ok);
    }
  });
});
