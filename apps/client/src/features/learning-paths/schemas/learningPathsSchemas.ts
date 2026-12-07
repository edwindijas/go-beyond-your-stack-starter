import { z } from 'zod';

export const skillRefSchema = z.object({
  id: z.number(),
  name: z.string(),
  type: z.string(),
});

/** A skill with `can_tutor` set, so it can be learned on the platform. */
export const learnableSkillSchema = skillRefSchema;

/** One `user_path` row. `id` is the user path id, `skill.id` is the skill id. */
export const userPathSchema = z.object({
  id: z.number(),
  skill: skillRefSchema,
  completed: z.boolean(),
  started_at: z.string(),
  updated_at: z.string(),
});

/** The part of a `user_skills` row this feature needs. */
export const userSkillSchema = z.object({
  id: z.string(),
  skill: skillRefSchema,
});

export type SkillRef = z.infer<typeof skillRefSchema>;
export type LearnableSkill = z.infer<typeof learnableSkillSchema>;
export type UserPath = z.infer<typeof userPathSchema>;
export type UserSkill = z.infer<typeof userSkillSchema>;
