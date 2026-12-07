import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { signUpSchema } from './authSchemas';

// Feature: client-auth, Property 8: Name and email normalization is idempotent and total
// **Validates: Requirements 5.3**

const NUM_RUNS = 100;

const padding = fc
  .array(fc.constantFrom(' ', '\t', '\n', '\r', '\u00a0', '\u2003'), { maxLength: 8 })
  .map((chars) => chars.join(''));

const nameCore = fc
  .string({ minLength: 1, maxLength: 100 })
  .filter((s) => s.trim().length >= 1 && s.trim().length <= 100);

const alnum = fc.constantFrom(...'abcdefghijklmnopqrstuvwxyz0123456789'.split(''));
const label = fc.array(alnum, { minLength: 1, maxLength: 10 }).map((c) => c.join(''));

const lowerEmail = fc
  .tuple(label, label, fc.constantFrom('com', 'org', 'net', 'io'))
  .map(([local, domain, tld]) => `${local}@${domain}.${tld}`);

const mixCase = (value: string, flags: boolean[]): string =>
  [...value].map((ch, i) => (flags[i % flags.length] ? ch.toUpperCase() : ch)).join('');

const base = {
  first_name: 'Ada',
  last_name: 'Lovelace',
  email: 'ada@example.com',
  password: 'password123',
};

describe('Property 8: signUpSchema normalization', () => {
  it('padding around first_name/last_name yields the same trimmed value', () => {
    fc.assert(
      fc.property(nameCore, nameCore, padding, padding, (first, last, p1, p2) => {
        const plain = signUpSchema.parse({ ...base, first_name: first, last_name: last });
        const padded = signUpSchema.parse({
          ...base,
          first_name: p1 + first + p2,
          last_name: p2 + last + p1,
        });
        expect(padded.first_name).toBe(first.trim());
        expect(padded.last_name).toBe(last.trim());
        expect(padded.first_name).toBe(plain.first_name);
        expect(padded.last_name).toBe(plain.last_name);
        // Idempotent: re-parsing the normalized output changes nothing.
        const again = signUpSchema.parse({
          ...base,
          first_name: padded.first_name,
          last_name: padded.last_name,
        });
        expect(again.first_name).toBe(padded.first_name);
        expect(again.last_name).toBe(padded.last_name);
      }),
      { numRuns: NUM_RUNS },
    );
  });

  it('email casing and padding yield the same lower-cased value', () => {
    fc.assert(
      fc.property(
        lowerEmail,
        fc.array(fc.boolean(), { minLength: 1, maxLength: 30 }),
        padding,
        padding,
        (email, flags, p1, p2) => {
          const parsed = signUpSchema.parse({
            ...base,
            email: p1 + mixCase(email, flags) + p2,
          });
          expect(parsed.email).toBe(email);
          const again = signUpSchema.parse({ ...base, email: parsed.email });
          expect(again.email).toBe(parsed.email);
        },
      ),
      { numRuns: NUM_RUNS },
    );
  });
});
