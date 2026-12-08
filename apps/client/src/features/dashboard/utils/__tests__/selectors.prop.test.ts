import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { makePath } from '../../schemas/__tests__/testdata/dashboardFixtures';
import type { PathStatus } from '../../schemas/dashboardSchemas';
import { activePaths, completedPaths } from '../selectors';

const pathArb = fc
  .array(
    fc.record({
      status: fc.constantFrom<PathStatus>('not_started', 'in_progress', 'completed'),
      at: fc.option(fc.integer({ min: 0, max: 2_000_000_000_000 }), { nil: null }),
    }),
    { maxLength: 20 },
  )
  .map((rows) =>
    rows.map((r, i) =>
      makePath(i + 1, {
        status: r.status,
        last_activity_at: r.at === null ? null : new Date(r.at).toISOString(),
      }),
    ),
  );

describe('path selectors', () => {
  it('split the paths into active and completed without losing or inventing any', () => {
    fc.assert(
      fc.property(pathArb, (paths) => {
        const ids = [...activePaths(paths), ...completedPaths(paths)]
          .map((p) => p.id)
          .sort((a, b) => a - b);
        expect(ids).toEqual(paths.map((p) => p.id));
        expect(activePaths(paths).every((p) => p.status !== 'completed')).toBe(true);
      }),
    );
  });
});
