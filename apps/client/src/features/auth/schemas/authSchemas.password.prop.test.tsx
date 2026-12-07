import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { signUpSchema } from './authSchemas';

const base = {
  first_name: 'Ada',
  last_name: 'Lovelace',
  email: 'ada@example.com',
};

const parse = (password: string) => signUpSchema.safeParse({ ...base, password });
const byteLength = (value: string): number => new TextEncoder().encode(value).length;

// Mix of 1-byte (ASCII), 2-byte (é), 3-byte (€, 日) and 4-byte (emoji) characters.
const MIXED_UNITS = ['a', 'Z', '9', '!', ' ', 'é', 'ß', '€', '日', '😀', '🚀'];

const passwordCandidates = fc.oneof(
  fc.string({ maxLength: 90 }),
  fc.string({ unit: 'grapheme', maxLength: 40 }),
  fc.string({ unit: fc.constantFrom(...MIXED_UNITS), maxLength: 40 }),
  fc.integer({ min: 0, max: 80 }).map((n) => 'a'.repeat(n)),
  // Two-byte characters straddling the 72-byte limit.
  fc.integer({ min: 0, max: 40 }).map((n) => 'é'.repeat(n)),
  // Four-byte characters straddling both limits.
  fc.integer({ min: 0, max: 20 }).map((n) => '😀'.repeat(n)),
);

describe('Property 12: Password byte-length boundary', () => {
  /**
   * **Validates: Requirements 5.8**
   */
  it('accepts a password iff its UTF-8 byte length is 8..72, else errors on password', () => {
    fc.assert(
      fc.property(passwordCandidates, (password) => {
        const bytes = byteLength(password);
        const result = parse(password);

        if (bytes >= 8 && bytes <= 72) {
          expect(result.success).toBe(true);
        } else {
          expect(result.success).toBe(false);
          if (!result.success) {
            expect(result.error.issues.some((i) => i.path[0] === 'password')).toBe(true);
          }
        }
      }),
      { numRuns: 300 },
    );
  });

  it('enforces the 8 and 72 byte boundaries, including multi-byte characters', () => {
    const cases: Array<[string, boolean]> = [
      ['a'.repeat(7), false],
      ['a'.repeat(8), true],
      ['a'.repeat(72), true],
      ['a'.repeat(73), false],
      ['é'.repeat(4), true], // 8 bytes, 4 code units
      ['é'.repeat(36), true], // 72 bytes
      ['é'.repeat(37), false], // 74 bytes
      ['😀'.repeat(2), true], // 8 bytes, 4 code units
      ['😀'.repeat(18), true], // 72 bytes
      ['😀'.repeat(19), false], // 76 bytes
    ];
    for (const [password, ok] of cases) {
      expect(parse(password).success).toBe(ok);
    }
  });
});
