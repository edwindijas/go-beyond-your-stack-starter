import { describe, expect, it } from 'vitest';
import { taskRoute } from '../paths';

describe('taskRoute', () => {
  it('builds the task URL from the user path id and task id', () => {
    expect(taskRoute(3, 9)).toBe('/learning-path/user/3/task/9');
  });
});
