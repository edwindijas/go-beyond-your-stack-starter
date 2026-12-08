import { z } from 'zod';

export const learningStatusSchema = z.enum(['new', 'adapt_and_fill_gaps', 'ignore']);
export const conceptLevelSchema = z.enum(['basic', 'intermediate', 'advanced']);

const countsSchema = z.object({
  total: z.number().int().nonnegative(),
  new: z.number().int().nonnegative(),
  adapt_and_fill_gaps: z.number().int().nonnegative(),
  ignore: z.number().int().nonnegative(),
});

const sourceSchema = z.object({
  skill: z.object({
    id: z.number(),
    name: z.string(),
    level: conceptLevelSchema,
  }),
  similarity: z.number().min(0).max(1).nullable(),
  source_construct: z.string().nullable(),
  target_construct: z.string().nullable(),
});

export const gapConceptSchema = z.object({
  id: z.number(),
  name: z.string(),
  description: z.string(),
  level: conceptLevelSchema,
  category: z.string(),
  parent_id: z.number().nullable(),
  learning_status: learningStatusSchema,
  explanation: z.string(),
  source: sourceSchema.nullable(),
});

export const gapAnalysisSchema = z.object({
  target_skill: z.object({
    id: z.number(),
    name: z.string(),
    language: z.string(),
  }),
  summary: countsSchema,
  levels: z.object({
    basic: countsSchema,
    intermediate: countsSchema,
    advanced: countsSchema,
  }),
  concepts: z.array(gapConceptSchema),
});

/** A skill that can be chosen as the target (same shape as the learning-paths skill list). */
export const targetSkillSchema = z.object({
  id: z.number(),
  name: z.string(),
  type: z.string(),
});

export const targetSkillsSchema = z.array(targetSkillSchema);

export type LearningStatus = z.infer<typeof learningStatusSchema>;
export type ConceptLevel = z.infer<typeof conceptLevelSchema>;
export type GapConcept = z.infer<typeof gapConceptSchema>;
export type GapAnalysis = z.infer<typeof gapAnalysisSchema>;
export type TargetSkill = z.infer<typeof targetSkillSchema>;
