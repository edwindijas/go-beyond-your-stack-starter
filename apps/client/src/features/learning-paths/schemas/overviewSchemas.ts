import { z } from 'zod';
import { skillRefSchema } from './learningPathsSchemas';

export const levelSchema = z.enum(['basic', 'intermediate', 'advanced']);
export const stageSchema = z.enum([
  'basic',
  'intermediate',
  'advanced',
  'completed',
  'not_started',
]);
export const actionSchema = z.enum(['start', 'continue', 'completed']);
export const taskStatusSchema = z.enum(['current', 'completed', 'upcoming']);

export const progressSchema = z.object({
  total_tasks: z.number(),
  completed_tasks: z.number(),
  remaining_tasks: z.number(),
  progress_percentage: z.number(),
  last_activity_at: z.string().nullable(),
});

export const overviewPathSchema = z.object({
  id: z.number(),
  skill: skillRefSchema.extend({ language: z.string().nullish() }),
  completed: z.boolean(),
  started_at: z.string(),
});

export const courseSchema = z.object({
  name: z.string(),
  description: z.string(),
  language: z.string(),
  difficulty: z.string(),
  scope: z.object({
    tasks: z.number(),
    concepts: z.number(),
    /** Personalised duration: adapt tasks count half. */
    estimated_minutes: z.number(),
    /** Sum of the stored task durations. */
    original_minutes: z.number(),
  }),
});

export const gapConceptSchema = z.object({
  id: z.number(),
  name: z.string(),
  description: z.string(),
  level: levelSchema,
  category: z.string(),
  learning_status: z.string(),
  learning_action: z.string(),
  explanation: z.string(),
  addressed: z.boolean(),
});

export const gapSchema = z.object({
  empty: z.boolean(),
  existing_skills: z.array(z.object({ name: z.string(), level: z.string() })),
  target_skill: z.object({ id: z.number(), name: z.string() }).passthrough(),
  current_level: z.string(),
  target_level: z.string(),
  groups: z.object({
    basic: z.array(gapConceptSchema),
    intermediate: z.array(gapConceptSchema),
    advanced: z.array(gapConceptSchema),
  }),
  known: z.array(gapConceptSchema),
  how_addressed: z.string(),
});

export const classificationSchema = z.enum(['adapt', 'new', 'no_need']);

export const analysisItemSchema = z.object({
  id: z.number(),
  name: z.string(),
  description: z.string(),
  category: z.string(),
  required_level: levelSchema,
  classification: classificationSchema,
  explanation: z.string(),
  existing_skill: z.string().nullable(),
  current_level: z.string().nullable(),
  similarity: z.number().nullable(),
  tasks: z.number(),
  original_minutes: z.number(),
  adjusted_minutes: z.number(),
});

export const skillAnalysisSchema = z.object({
  summary: z.object({
    covered: z.number(),
    adapt: z.number(),
    new: z.number(),
    total: z.number(),
  }),
  covered: z.array(analysisItemSchema),
  adapt: z.array(analysisItemSchema),
  new: z.array(analysisItemSchema),
  complete: z.boolean(),
});

export const overviewSchema = z.object({
  path: overviewPathSchema.nullable(),
  course: courseSchema,
  gap: gapSchema,
  analysis: skillAnalysisSchema,
  progress: progressSchema,
  stage: stageSchema,
  action: actionSchema,
  next_task_id: z.number().nullable(),
  has_path: z.boolean().optional(),
});

export const taskConceptSchema = z.object({
  id: z.number(),
  name: z.string(),
  description: z.string(),
  level: levelSchema,
  category: z.string(),
});

export const taskItemSchema = z.object({
  id: z.number(),
  position: z.number(),
  status: taskStatusSchema,
  completed: z.boolean(),
  completed_at: z.string().nullable(),
  concept: taskConceptSchema,
  task: z
    .object({
      title: z.string(),
      difficulty: z.string(),
      estimated_minutes: z.number(),
      expected_outcome: z.string(),
      type: z.string(),
    })
    .nullable(),
});

export const structureGroupSchema = z.object({
  category: z.string(),
  level: levelSchema,
  total: z.number(),
  completed: z.number(),
  concepts: z.array(z.object({ id: z.number(), name: z.string(), completed: z.boolean() })),
});

export const taskDetailSchema = z.object({
  description: z.string(),
  question: z.string(),
  hints: z.array(z.string()),
});
export const taskOverviewSchema = z.object({
  task: taskItemSchema,
  detail: taskDetailSchema.nullable(),
  path: z.object({ id: z.number(), name: z.string() }),
  progress: progressSchema,
  current: taskItemSchema.nullable(),
  previous_task_id: z.number().nullable(),
  next_task_id: z.number().nullable(),
  upcoming: z.array(taskItemSchema),
  completed: z.array(taskItemSchema),
  structure: z.array(structureGroupSchema),
});

export const progressViewSchema = z.object({
  progress: progressSchema,
  stage: stageSchema,
  next_task_id: z.number().nullable(),
});

/**
 * Response of `POST /users/me/paths`. The server sends the path fields at the top
 * level beside `task_count`, `created` and `next_task_id`; they are grouped into `path`.
 */
export const startResultSchema = overviewPathSchema
  .extend({
    created: z.boolean(),
    task_count: z.number(),
    next_task_id: z.number().nullable(),
  })
  .transform(({ created, task_count, next_task_id, ...path }) => ({
    path,
    created,
    task_count,
    next_task_id,
  }));

export type Level = z.infer<typeof levelSchema>;
export type Progress = z.infer<typeof progressSchema>;
export type GapConcept = z.infer<typeof gapConceptSchema>;
export type Classification = z.infer<typeof classificationSchema>;
export type AnalysisItem = z.infer<typeof analysisItemSchema>;
export type SkillAnalysis = z.infer<typeof skillAnalysisSchema>;
export type Overview = z.infer<typeof overviewSchema>;
export type TaskItem = z.infer<typeof taskItemSchema>;
export type TaskDetail = z.infer<typeof taskDetailSchema>;
export type TaskOverview = z.infer<typeof taskOverviewSchema>;
export type ProgressView = z.infer<typeof progressViewSchema>;
export type StartResult = z.output<typeof startResultSchema>;
export type StartResponse = z.input<typeof startResultSchema>;
