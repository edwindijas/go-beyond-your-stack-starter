import { z } from 'zod';
import { taskOverviewSchema } from './overviewSchemas';

export const questionSchema = z.object({
  question: z.string(),
  options: z.array(z.object({ id: z.string(), code: z.string() })).min(2),
});

export const verdictSchema = z.object({
  correct: z.boolean(),
  explanation: z.string(),
  task: taskOverviewSchema.nullable(),
});

export type Question = z.infer<typeof questionSchema>;
export type Verdict = z.infer<typeof verdictSchema>;
