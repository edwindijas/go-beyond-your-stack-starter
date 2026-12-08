import fc from 'fast-check';
import { describe, it, expect } from 'vitest';
import { CONCEPT_LEVELS, groupByLevel, type GroupableConcept } from '../groupByLevel';

const STATUSES = ['ignore', 'not_started', 'in_progress', 'done'] as const;

const conceptsArb = fc
  .array(
    fc.record({
      level: fc.constantFrom(...CONCEPT_LEVELS),
      parent_id: fc.constant<number | null>(null),
      learning_status: fc.constantFrom(...STATUSES),
    }),
    { maxLength: 40 },
  )
  .map((items): GroupableConcept[] =>
    items.map((item, index) => ({ ...item, id: index + 1, name: `concept-${index + 1}` })),
  );

describe('Property 13: Concept ordering within a section', () => {
  it('puts non-ignore before ignore, keeps relative order and the same concepts', () => {
    // **Validates: Requirements 13.6**
    fc.assert(
      fc.property(conceptsArb, (concepts) => {
        const grouped = groupByLevel(concepts);

        for (const level of CONCEPT_LEVELS) {
          const section = grouped[level];
          const expected = concepts.filter((c) => c.level === level);

          // Same concepts in the section.
          expect([...section].map((c) => c.id).sort((a, b) => a - b)).toEqual(
            expected.map((c) => c.id).sort((a, b) => a - b),
          );

          // Every non-ignore concept precedes every ignore concept.
          const firstIgnore = section.findIndex((c) => c.learning_status === 'ignore');
          if (firstIgnore !== -1) {
            expect(section.slice(firstIgnore).every((c) => c.learning_status === 'ignore')).toBe(
              true,
            );
          }

          // Original relative order is kept inside each group.
          const active = expected.filter((c) => c.learning_status !== 'ignore');
          const ignored = expected.filter((c) => c.learning_status === 'ignore');
          expect(section.map((c) => c.id)).toEqual([...active, ...ignored].map((c) => c.id));
        }
      }),
      { numRuns: 100 },
    );
  });
});
