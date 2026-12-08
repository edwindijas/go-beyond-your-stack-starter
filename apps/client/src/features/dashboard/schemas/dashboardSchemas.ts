import { z } from 'zod';

export const pathStatusSchema = z.enum(['not_started', 'in_progress', 'completed']);

export const dashboardStatsSchema = z.object({
  active_paths: z.number(),
  completed_paths: z.number(),
  completed_tasks: z.number(),
  remaining_tasks: z.number(),
});

export const weekDaySchema = z.object({
  /** Calendar day `YYYY-MM-DD` in the user's time zone. */
  date: z.string(),
  active: z.boolean(),
});

export const streakSchema = z.object({
  current: z.number(),
  longest: z.number(),
  active_today: z.boolean(),
  last_active_date: z.string().nullable(),
  today: z.string(),
  /** Monday to Sunday of the current week. */
  week: z.array(weekDaySchema),
});

export const dashboardPathSchema = z.object({
  /** `user_path.id`. */
  id: z.number(),
  skill: z.object({ id: z.number(), name: z.string(), type: z.string() }),
  description: z.string(),
  status: pathStatusSchema,
  total_tasks: z.number(),
  completed_tasks: z.number(),
  progress_percentage: z.number(),
  last_activity_at: z.string().nullable(),
  next_task_id: z.number().nullable(),
  started_at: z.string(),
});

export const dashboardSchema = z.object({
  stats: dashboardStatsSchema,
  streak: streakSchema,
  paths: z.array(dashboardPathSchema),
});

export type PathStatus = z.infer<typeof pathStatusSchema>;
export type DashboardStats = z.infer<typeof dashboardStatsSchema>;
export type WeekDay = z.infer<typeof weekDaySchema>;
export type Streak = z.infer<typeof streakSchema>;
export type DashboardPath = z.infer<typeof dashboardPathSchema>;
export type Dashboard = z.infer<typeof dashboardSchema>;
