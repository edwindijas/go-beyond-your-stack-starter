// Feature: task-workspace-redesign, Property 8
// Validates: Requirements 7.2
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { buildTaskIntro } from '../taskIntro';

const shortText = fc.string({ minLength: 1, maxLength: 12 });
const longText = fc.string({ minLength: 20, maxLength: 200 });

describe('buildTaskIntro (property)', () => {
  it('is non-empty and does not contain the description or question', () => {
    fc.assert(
      fc.property(
        fc.record({
          tags: fc.array(shortText, { maxLength: 5 }),
          difficulty: fc.constantFrom('easy', 'medium', 'hard'),
          estimated_minutes: fc.integer({ min: 1, max: 240 }),
          description: longText,
          question: longText,
        }),
        shortText,
        (definition, conceptName) => {
          const intro = buildTaskIntro(definition, conceptName);
          expect(intro.trim()).not.toBe('');
          expect(intro).not.toContain(definition.description);
          expect(intro).not.toContain(definition.question);
        },
      ),
      { numRuns: 100 },
    );
  });
});
