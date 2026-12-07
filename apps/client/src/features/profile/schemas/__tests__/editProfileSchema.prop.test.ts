import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { editProfileSchema } from '../profileSchemas';

// Feature: profile-and-skills-management, Property 2: Edit form schema matches the server rules
// **Validates: Requirements 11.4**

const usernameChars = 'abcXYZ019_.-';
const padding = fc.stringMatching(/^[ \t\n]{0,3}$/);

const nameArb = fc.oneof(
  fc.string({ maxLength: 8 }),
  fc.string({ minLength: 95, maxLength: 106 }),
  fc.tuple(padding, fc.string({ maxLength: 6 }), padding).map((p) => p.join('')),
  padding,
);

const usernameArb = fc.oneof(
  fc.string({ maxLength: 8 }),
  fc.string({ unit: fc.constantFrom(...usernameChars), maxLength: 8 }),
  fc.string({ unit: fc.constantFrom(...usernameChars), minLength: 98, maxLength: 103 }),
  fc
    .tuple(padding, fc.string({ unit: fc.constantFrom(...usernameChars), maxLength: 6 }), padding)
    .map((p) => p.join('')),
  padding,
);

// Server rules, written independently of the schema.
const serverAccepts = (first: string, last: string, username: string): boolean => {
  const nameOk = (value: string) => {
    const n = Array.from(value.trim()).length;
    return n >= 1 && n <= 100;
  };
  const u = username.trim();
  const usernameOk = u === '' || /^[A-Za-z0-9_.-]{3,100}$/.test(u);
  return nameOk(first) && nameOk(last) && usernameOk;
};

describe('editProfileSchema matches the server rules (property)', () => {
  it('accepts iff the server rules hold, and output equals trimmed input', () => {
    fc.assert(
      fc.property(nameArb, nameArb, usernameArb, (first_name, last_name, username) => {
        const result = editProfileSchema.safeParse({ first_name, last_name, username });
        expect(result.success).toBe(serverAccepts(first_name, last_name, username));
        if (result.success) {
          expect(result.data).toEqual({
            first_name: first_name.trim(),
            last_name: last_name.trim(),
            username: username.trim(),
          });
        }
      }),
      { numRuns: 200 },
    );
  });
});
