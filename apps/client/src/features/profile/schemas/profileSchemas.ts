import { z } from 'zod';

// Lengths count characters (code points), like the server's rune count.
const charLength = (value: string): number => Array.from(value).length;

export const skillLevelSchema = z.enum(['basic', 'intermediate', 'advanced']);

export const skillRefSchema = z.object({
  id: z.number(),
  name: z.string(),
  type: z.string(),
});

export const userSkillSchema = z.object({
  id: z.string(),
  skill: skillRefSchema,
  skill_level: skillLevelSchema,
  locked: z.boolean(),
  created_at: z.string(),
  updated_at: z.string(),
});

export const availableSkillSchema = skillRefSchema;

export const profileSchema = z.object({
  first_name: z.string(),
  last_name: z.string(),
  username: z.string().nullable(),
  email: z.string(),
  skills: z.array(userSkillSchema),
});

const nameField = (label: string) =>
  z
    .string()
    .trim()
    .min(1, `${label} is required`)
    .refine((value) => charLength(value) <= 100, `${label} is too long`);

// An empty username (after trimming) is allowed and means "no username".
export const editProfileSchema = z.object({
  first_name: nameField('First name'),
  last_name: nameField('Last name'),
  username: z
    .string()
    .trim()
    .refine(
      (value) => value === '' || /^[A-Za-z0-9_.-]{3,100}$/.test(value),
      'Use 3 to 100 letters, digits, underscores, dots or hyphens',
    ),
});

export const addSkillSchema = z.object({
  skill_id: z.number().int().positive(),
  skill_level: skillLevelSchema,
});

export const updateSkillSchema = z.object({
  skill_level: skillLevelSchema,
});

export type Profile = z.infer<typeof profileSchema>;
export type UserSkillEntry = z.infer<typeof userSkillSchema>;
export type AvailableSkill = z.infer<typeof availableSkillSchema>;
export type EditProfileInput = z.input<typeof editProfileSchema>;
export type EditProfileValues = z.output<typeof editProfileSchema>;
export type AddSkillInput = z.infer<typeof addSkillSchema>;
export type UpdateSkillInput = z.infer<typeof updateSkillSchema>;
