export interface GroupableTask {
  id: number;
  position: number;
  completed: boolean;
}

export interface TaskGroups<T extends GroupableTask> {
  upcoming: T[];
  current: T | null;
  completed: T[];
}

export interface TaskNeighbours {
  previousId: number | null;
  nextId: number | null;
}

/** Sorts by position, then id. Does not mutate the input. */
const inTaskOrder = <T extends GroupableTask>(tasks: readonly T[]): T[] =>
  [...tasks].sort((a, b) => a.position - b.position || a.id - b.id);

/**
 * Partitions tasks into completed, current and upcoming, each in task order.
 * The current task is the first incomplete one; every other incomplete task
 * is upcoming.
 */
export const splitTasks = <T extends GroupableTask>(tasks: readonly T[]): TaskGroups<T> => {
  const ordered = inTaskOrder(tasks);
  const completed: T[] = [];
  const upcoming: T[] = [];
  let current: T | null = null;
  for (const task of ordered) {
    if (task.completed) {
      completed.push(task);
    } else if (current === null) {
      current = task;
    } else {
      upcoming.push(task);
    }
  }
  return { upcoming, current, completed };
};

/**
 * Returns the ids before and after the given task in task order, or null at
 * the ends. Returns null when the id is not in the list.
 */
export const neighbours = (tasks: readonly GroupableTask[], id: number): TaskNeighbours | null => {
  const ordered = inTaskOrder(tasks);
  const index = ordered.findIndex((task) => task.id === id);
  if (index === -1) {
    return null;
  }
  return {
    previousId: index > 0 ? ordered[index - 1].id : null,
    nextId: index < ordered.length - 1 ? ordered[index + 1].id : null,
  };
};
