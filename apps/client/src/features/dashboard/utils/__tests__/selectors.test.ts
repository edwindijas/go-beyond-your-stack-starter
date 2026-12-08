import { describe, expect, it } from 'vitest';
import { makePath } from '../../schemas/__tests__/testdata/dashboardFixtures';
import { activePaths, completedPaths, goToTasksRoute } from '../selectors';

describe('activePaths', () => {
  it('drops completed paths and puts the most recent activity first', () => {
    const paths = [
      makePath(1, { status: 'in_progress', last_activity_at: '2026-05-01T00:00:00Z' }),
      makePath(2, { status: 'completed', last_activity_at: '2026-05-12T00:00:00Z' }),
      makePath(3, { status: 'in_progress', last_activity_at: '2026-05-10T00:00:00Z' }),
      makePath(4, { status: 'not_started' }),
      makePath(5, { status: 'not_started' }),
    ];
    expect(activePaths(paths).map((p) => p.id)).toEqual([3, 1, 4, 5]);
  });
});

describe('completedPaths', () => {
  it('keeps only completed paths', () => {
    const paths = [makePath(1), makePath(2, { status: 'completed' })];
    expect(completedPaths(paths).map((p) => p.id)).toEqual([2]);
  });
});

describe('goToTasksRoute', () => {
  it("opens the path's next task", () => {
    expect(goToTasksRoute(makePath(7, { next_task_id: 42 }))).toBe('/learning-path/user/7/task/42');
  });

  it('falls back to the path overview when no task is left', () => {
    expect(goToTasksRoute(makePath(7, { next_task_id: null }))).toBe('/learning-path/user/7');
  });
});
