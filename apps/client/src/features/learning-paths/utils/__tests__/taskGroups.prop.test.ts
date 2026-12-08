import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { neighbours, splitTasks, type GroupableTask } from '../taskGroups';

const tasksArb = fc
  .uniqueArray(fc.integer({ min: 1, max: 10_000 }), { maxLength: 30 })
  .chain((ids) =>
    fc.tuple(
      fc.constant(ids),
      fc.array(fc.integer({ min: 0, max: 10 }), {
        minLength: ids.length,
        maxLength: ids.length,
      }),
      fc.array(fc.boolean(), {
        minLength: ids.length,
        maxLength: ids.length,
      }),
    ),
  )
  .map(([ids, positions, flags]) =>
    ids.map((id, i): GroupableTask => ({
      id,
      position: positions[i],
      completed: flags[i],
    })),
  );

const sorted = (tasks: GroupableTask[]) =>
  [...tasks].sort((a, b) => a.position - b.position || a.id - b.id);

describe('taskGroups properties', () => {
  /** **Validates: Requirements 10.2, 10.5, 10.6, 13.4** */
  it('Property 13: splitTasks partitions in task order', () => {
    fc.assert(
      fc.property(tasksArb, (tasks) => {
        const { upcoming, current, completed } = splitTasks(tasks);
        const ordered = sorted(tasks);
        const firstIncomplete = ordered.find((t) => !t.completed) ?? null;

        expect(current).toEqual(firstIncomplete);
        expect(completed).toEqual(ordered.filter((t) => t.completed));
        expect(upcoming).toEqual(ordered.filter((t) => !t.completed && t !== firstIncomplete));

        const all = [...completed, ...(current ? [current] : []), ...upcoming];
        expect(all.map((t) => t.id).sort((a, b) => a - b)).toEqual(
          tasks.map((t) => t.id).sort((a, b) => a - b),
        );
      }),
    );
  });

  /** **Validates: Requirements 10.2, 13.4** */
  it('Property 13: splitTasks is independent of input order', () => {
    fc.assert(
      fc.property(
        tasksArb.chain((tasks) =>
          fc.tuple(
            fc.constant(tasks),
            fc.shuffledSubarray(tasks, {
              minLength: tasks.length,
              maxLength: tasks.length,
            }),
          ),
        ),
        ([tasks, shuffled]) => {
          expect(splitTasks(shuffled)).toEqual(splitTasks(tasks));
        },
      ),
    );
  });

  /** **Validates: Requirements 10.8, 13.4** */
  it('Property 13: neighbours returns adjacent ids in task order', () => {
    fc.assert(
      fc.property(tasksArb, (tasks) => {
        const ordered = sorted(tasks);
        ordered.forEach((task, i) => {
          expect(neighbours(tasks, task.id)).toEqual({
            previousId: i > 0 ? ordered[i - 1].id : null,
            nextId: i < ordered.length - 1 ? ordered[i + 1].id : null,
          });
        });
        expect(neighbours(tasks, -1)).toBeNull();
      }),
    );
  });

  it('returns empty groups for an empty list', () => {
    expect(splitTasks([])).toEqual({ upcoming: [], current: null, completed: [] });
    expect(neighbours([], 1)).toBeNull();
  });
});
