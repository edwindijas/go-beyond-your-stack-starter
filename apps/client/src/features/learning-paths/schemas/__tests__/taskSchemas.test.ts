import { describe, expect, it } from 'vitest';
import {
  latestSubmissionResponseSchema,
  lockErrorDataSchema,
  submissionRequestSchema,
  submissionResponseSchema,
  taskOverviewSchema,
  verificationResultSchema,
} from '../taskSchemas';
import { taskWorkspaceOverviewFixture, verificationFixture } from './testdata/taskFixtures';

describe('taskOverviewSchema (workspace)', () => {
  it('parses a valid overview', () => {
    expect(taskOverviewSchema.parse(taskWorkspaceOverviewFixture)).toEqual(
      taskWorkspaceOverviewFixture,
    );
  });

  it('accepts a locked neighbour with a null title', () => {
    const value = {
      ...taskWorkspaceOverviewFixture,
      next: { id: 13, title: null, access: 'locked' },
    };
    expect(taskOverviewSchema.safeParse(value).success).toBe(true);
  });

  it('accepts a null definition', () => {
    const input = {
      ...taskWorkspaceOverviewFixture,
      task: { ...taskWorkspaceOverviewFixture.task, definition: null },
    };
    expect(taskOverviewSchema.parse(input).task.definition).toBeNull();
  });
  it('rejects an unknown access value', () => {
    expect(
      taskOverviewSchema.safeParse({ ...taskWorkspaceOverviewFixture, access: 'open' }).success,
    ).toBe(false);
  });
});

describe('submission schemas', () => {
  const response = {
    id: 5,
    language: 'python',
    status: 'pending',
    created_at: '2026-01-01T00:00:00Z',
  };

  it('parses a request, a response and a latest response with code', () => {
    expect(submissionRequestSchema.safeParse({ language: 'go', code: 'x' }).success).toBe(true);
    expect(submissionResponseSchema.parse(response)).toEqual(response);
    expect(latestSubmissionResponseSchema.parse({ ...response, code: 'print(1)' }).code).toBe(
      'print(1)',
    );
  });

  it('requires code in the latest response and rejects a bad status', () => {
    expect(latestSubmissionResponseSchema.safeParse(response).success).toBe(false);
    expect(submissionResponseSchema.safeParse({ ...response, status: 'done' }).success).toBe(false);
  });
});

describe('lockErrorDataSchema', () => {
  it('requires a numeric current_task_id', () => {
    expect(lockErrorDataSchema.parse({ current_task_id: 12 })).toEqual({ current_task_id: 12 });
    expect(lockErrorDataSchema.safeParse({}).success).toBe(false);
  });
});

describe('verificationResultSchema', () => {
  it('parses a valid result and rejects a missing list', () => {
    expect(verificationResultSchema.parse(verificationFixture)).toEqual(verificationFixture);
    const rest: Record<string, unknown> = { ...verificationFixture };
    delete rest.strengths;
    expect(verificationResultSchema.safeParse(rest).success).toBe(false);
  });
});
