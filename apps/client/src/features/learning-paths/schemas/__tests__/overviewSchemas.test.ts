import { describe, expect, it } from 'vitest';
import {
  overviewSchema,
  progressViewSchema,
  startResultSchema,
  taskItemSchema,
  taskOverviewSchema,
} from '../overviewSchemas';
import {
  overviewFixture,
  progressFixture,
  startResponseFixture,
  startResultFixture,
  taskFixture,
  taskOverviewFixture,
} from './testdata/overviewFixtures';

describe('overviewSchema', () => {
  it('parses a valid overview', () => {
    expect(overviewSchema.parse(overviewFixture)).toEqual(overviewFixture);
  });

  it('accepts a preview with null path and has_path flag', () => {
    const preview = { ...overviewFixture, path: null, action: 'start', has_path: false };
    expect(overviewSchema.safeParse(preview).success).toBe(true);
  });

  it('rejects an unknown action', () => {
    expect(overviewSchema.safeParse({ ...overviewFixture, action: 'pause' }).success).toBe(false);
  });

  it('rejects a missing progress block', () => {
    const rest: Partial<typeof overviewFixture> = { ...overviewFixture };
    delete rest.progress;
    expect(overviewSchema.safeParse(rest).success).toBe(false);
  });

  it('rejects an invalid concept level', () => {
    const bad = structuredClone(overviewFixture);
    (bad.gap.groups.basic[0] as { level: string }).level = 'expert';
    expect(overviewSchema.safeParse(bad).success).toBe(false);
  });
});

describe('taskItemSchema', () => {
  it('parses a task and a task without a definition', () => {
    expect(taskItemSchema.safeParse(taskFixture).success).toBe(true);
    expect(taskItemSchema.safeParse({ ...taskFixture, task: null }).success).toBe(true);
  });

  it('rejects an unknown status', () => {
    expect(taskItemSchema.safeParse({ ...taskFixture, status: 'done' }).success).toBe(false);
  });
});

describe('taskOverviewSchema', () => {
  it('parses a valid task overview', () => {
    expect(taskOverviewSchema.parse(taskOverviewFixture)).toEqual(taskOverviewFixture);
  });

  it('accepts a null current task', () => {
    expect(taskOverviewSchema.safeParse({ ...taskOverviewFixture, current: null }).success).toBe(
      true,
    );
  });

  it('rejects a non-array structure', () => {
    expect(taskOverviewSchema.safeParse({ ...taskOverviewFixture, structure: {} }).success).toBe(
      false,
    );
  });
});

describe('progressViewSchema and startResultSchema', () => {
  it('parses a progress view', () => {
    const view = { progress: progressFixture, stage: 'completed', next_task_id: null };
    expect(progressViewSchema.safeParse(view).success).toBe(true);
  });

  it('rejects a progress view with a non-numeric count', () => {
    const view = {
      progress: { ...progressFixture, total_tasks: '4' },
      stage: 'basic',
      next_task_id: 1,
    };
    expect(progressViewSchema.safeParse(view).success).toBe(false);
  });

  it('parses the flat start response into a start result', () => {
    const parsed = startResultSchema.safeParse(startResponseFixture);
    expect(parsed.success && parsed.data).toEqual(startResultFixture);
  });
  it('rejects a start response without a created flag or a path id', () => {
    const noCreated: Partial<typeof startResponseFixture> = { ...startResponseFixture };
    delete noCreated.created;
    expect(startResultSchema.safeParse(noCreated).success).toBe(false);
    const noId: Partial<typeof startResponseFixture> = { ...startResponseFixture };
    delete noId.id;
    expect(startResultSchema.safeParse(noId).success).toBe(false);
  });
});
