import { z } from 'zod';
import { levelSchema } from './overviewSchemas';

export const taskAccessSchema = z.enum(['completed', 'current', 'locked']);
export const submissionStatusSchema = z.enum(['pending', 'verified', 'rejected']);

export const taskConceptSchema = z.object({
  name: z.string(),
  description: z.string(),
  level: levelSchema,
  category: z.string(),
});

export const taskDefinitionSchema = z.object({
  title: z.string(),
  type: z.string(),
  difficulty: z.string(),
  estimated_minutes: z.number(),
  description: z.string(),
  question: z.string(),
  expected_outcome: z.string(),
  hints: z.array(z.string()),
  tags: z.array(z.string()),
  languages: z.array(z.string()),
  reference_language: z.string(),
  has_choice_question: z.boolean(),
});

export const taskNeighbourSchema = z.object({
  id: z.number(),
  title: z.string().nullable(),
  access: taskAccessSchema,
});

export const taskOverviewSchema = z.object({
  task: z.object({
    id: z.number(),
    completed: z.boolean(),
    completed_at: z.string().nullable(),
    concept: taskConceptSchema,
    definition: taskDefinitionSchema.nullable(),
  }),
  path: z.object({ id: z.number(), name: z.string(), language: z.string() }),
  access: taskAccessSchema,
  current_task_id: z.number().nullable(),
  previous: taskNeighbourSchema.nullable(),
  next: taskNeighbourSchema.nullable(),
  position: z.object({ index: z.number(), total: z.number() }),
});

export const submissionRequestSchema = z.object({
  language: z.string().min(1),
  code: z.string(),
});

export const submissionResponseSchema = z.object({
  id: z.number(),
  language: z.string(),
  status: submissionStatusSchema,
  created_at: z.string(),
});

export const latestSubmissionResponseSchema = submissionResponseSchema.extend({
  code: z.string(),
});

export const lockErrorDataSchema = z.object({ current_task_id: z.number() });

export const verificationResultSchema = z.object({
  status: submissionStatusSchema,
  outcome_achieved: z.boolean(),
  feedback: z.string(),
  strengths: z.array(z.string()),
  improvements: z.array(z.string()),
  suggestions: z.array(z.string()),
  recommendations: z.array(z.string()),
});

export type TaskAccess = z.infer<typeof taskAccessSchema>;
export type SubmissionStatus = z.infer<typeof submissionStatusSchema>;
export type TaskNeighbour = z.infer<typeof taskNeighbourSchema>;
export type TaskDefinition = z.infer<typeof taskDefinitionSchema>;
export type TaskWorkspaceOverview = z.infer<typeof taskOverviewSchema>;
export type SubmissionRequest = z.infer<typeof submissionRequestSchema>;
export type SubmissionResponse = z.infer<typeof submissionResponseSchema>;
export type LatestSubmissionResponse = z.infer<typeof latestSubmissionResponseSchema>;
export type LockErrorData = z.infer<typeof lockErrorDataSchema>;
export type VerificationResult = z.infer<typeof verificationResultSchema>;
