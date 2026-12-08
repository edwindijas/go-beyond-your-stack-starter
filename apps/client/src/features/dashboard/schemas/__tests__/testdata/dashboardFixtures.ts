import type { Dashboard, DashboardPath, Streak } from '../../dashboardSchemas';

export const makePath = (id: number, overrides: Partial<DashboardPath> = {}): DashboardPath => ({
  id,
  skill: { id: id * 10, name: `Skill ${id}`, type: 'language' },
  description: `Learn Skill ${id} through 4 tasks.`,
  status: 'not_started',
  total_tasks: 4,
  completed_tasks: 0,
  progress_percentage: 0,
  last_activity_at: null,
  next_task_id: id * 100,
  started_at: '2026-01-01T00:00:00Z',
  ...overrides,
});

/** Wednesday 2026-05-13: the week runs from Monday the 11th to Sunday the 17th. */
export const makeStreak = (overrides: Partial<Streak> = {}): Streak => ({
  current: 0,
  longest: 0,
  active_today: false,
  last_active_date: null,
  today: '2026-05-13',
  week: ['11', '12', '13', '14', '15', '16', '17'].map((d) => ({
    date: `2026-05-${d}`,
    active: false,
  })),
  ...overrides,
});

export const emptyDashboard: Dashboard = {
  stats: { active_paths: 0, completed_paths: 0, completed_tasks: 0, remaining_tasks: 0 },
  streak: makeStreak(),
  paths: [],
};

/** Paths exist but nothing is completed yet. */
export const notStartedDashboard: Dashboard = {
  stats: { active_paths: 2, completed_paths: 0, completed_tasks: 0, remaining_tasks: 8 },
  streak: makeStreak(),
  paths: [makePath(1), makePath(2)],
};

/** One path in progress, one completed, with a streak of two days. */
export const activeDashboard: Dashboard = {
  stats: { active_paths: 1, completed_paths: 1, completed_tasks: 6, remaining_tasks: 2 },
  streak: makeStreak({
    current: 2,
    longest: 3,
    active_today: true,
    last_active_date: '2026-05-13',
    week: makeStreak().week.map((d) => ({
      ...d,
      active: ['2026-05-12', '2026-05-13'].includes(d.date),
    })),
  }),
  paths: [
    makePath(1, {
      status: 'in_progress',
      completed_tasks: 2,
      progress_percentage: 50,
      last_activity_at: '2026-05-13T08:00:00Z',
      next_task_id: 103,
    }),
    makePath(2, {
      status: 'completed',
      completed_tasks: 4,
      progress_percentage: 100,
      last_activity_at: '2026-05-10T08:00:00Z',
      next_task_id: null,
    }),
  ],
};

/** Every path completed and the streak has ended. */
export const allDoneDashboard: Dashboard = {
  stats: { active_paths: 0, completed_paths: 1, completed_tasks: 4, remaining_tasks: 0 },
  streak: makeStreak({ current: 0, longest: 4, last_active_date: '2026-05-09' }),
  paths: [
    makePath(2, {
      status: 'completed',
      completed_tasks: 4,
      progress_percentage: 100,
      last_activity_at: '2026-05-09T08:00:00Z',
      next_task_id: null,
    }),
  ],
};
