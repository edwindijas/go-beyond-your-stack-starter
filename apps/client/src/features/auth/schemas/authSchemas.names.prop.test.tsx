import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { signUpSchema } from './authSchemas';

const valid = {
  first_name: 'Ada',
  last_name: 'Lovelace',
  email: 'ada@example.com',
  password: 'password123',
};

const whitespace = fc.stringMatching(/^[ \t\n]{0,5}$/);
// Core text has no leading/trailing whitespace, so its length is the trimmed length.
const core = (min: number, max: number) =>
  fc.string({ minLength: min, maxLength: max }).filter((s) => s.trim().length === s.length);

const nameInput = fc
  .oneof(
    fc.tuple(whitespace, core(0, 3), whitespace),
    fc.tuple(whitespace, core(98, 102), whitespace),
    fc.tuple(whitespace, core(0, 150), whitespace),
  )
  .map(([a, b, c]) => a + b + c);

describe('Property 9: First/last name length boundary', () => {
  /** **Validates: Requirements 5.4** */
  it.each(['first_name', 'last_name'] as const)(
    '%s is accepted iff its trimmed length is 1..100, else a field error',
    (field) => {
      fc.assert(
        fc.property(nameInput, (value) => {
          const result = signUpSchema.safeParse({ ...valid, [field]: value });
          const len = value.trim().length;
          if (len >= 1 && len <= 100) {
            expect(result.success).toBe(true);
          } else {
            expect(result.success).toBe(false);
            if (!result.success) {
              expect(result.error.issues.some((i) => i.path[0] === field)).toBe(true);
            }
          }
        }),
        { numRuns: 200 },
      );
    },
  );
});
