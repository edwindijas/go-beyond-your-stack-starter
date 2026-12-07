import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { displayName, initialsOf } from '../initials';

// Trimmed, non-empty names so that trimming never changes their meaning.
const nameArb = fc
  .string({ unit: 'grapheme', minLength: 1, maxLength: 20 })
  .filter((value) => value.trim() === value && value.length > 0);

const firstCodePointUpper = (value: string): string => Array.from(value)[0].toUpperCase();

describe('initials properties', () => {
  // Feature: deepdive-sidebar-shell, Property 3: Name and initials derive from the user
  // **Validates: Requirements 5.2, 5.3**
  it('derives the display name and initials from the first and last names', () => {
    fc.assert(
      fc.property(nameArb, nameArb, fc.emailAddress(), (first, last, email) => {
        expect(displayName(first, last, email)).toBe(`${first} ${last}`);
        expect(initialsOf(first, last, email)).toBe(
          `${firstCodePointUpper(first)}${firstCodePointUpper(last)}`,
        );
      }),
      { numRuns: 100 },
    );
  });
});
