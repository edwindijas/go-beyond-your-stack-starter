import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { verificationResultSchema } from '../taskSchemas';

describe('verificationResultSchema properties', () => {
  // Feature: task-workspace-redesign, Property 17: Verification result round trip
  // **Validates: Requirements 17.1, 17.2, 17.5**
  // The "panel omits empty lists" half is covered by the VerificationPanel tests (task 10.6).
  it('round-trips every well-formed result through JSON and the schema', () => {
    fc.assert(
      fc.property(
        fc.record({
          status: fc.constantFrom('pending', 'verified', 'rejected'),
          outcome_achieved: fc.boolean(),
          feedback: fc.string(),
          strengths: fc.array(fc.string()),
          improvements: fc.array(fc.string()),
          suggestions: fc.array(fc.string()),
          recommendations: fc.array(fc.string()),
        }),
        (value) => {
          expect(verificationResultSchema.parse(JSON.parse(JSON.stringify(value)))).toEqual(value);
        },
      ),
      { numRuns: 100 },
    );
  });

  it('rejects a result with an unknown status', () => {
    fc.assert(
      fc.property(
        fc.string().filter((s) => !['pending', 'verified', 'rejected'].includes(s)),
        (status) => {
          const result = verificationResultSchema.safeParse({
            status,
            outcome_achieved: false,
            feedback: '',
            strengths: [],
            improvements: [],
            suggestions: [],
            recommendations: [],
          });
          expect(result.success).toBe(false);
        },
      ),
      { numRuns: 100 },
    );
  });
});
