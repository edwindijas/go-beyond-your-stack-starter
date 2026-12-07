import { z } from 'zod';

import { ApiError, apiRequest } from '@/features/auth';
import {
  learnableSkillSchema,
  userPathSchema,
  userSkillSchema,
  type LearnableSkill,
  type UserPath,
  type UserSkill,
} from '../schemas/learningPathsSchemas';

const SKILLS_PATH = '/api/v1/learning-paths/skills';
const USER_PATHS_PATH = '/api/v1/users/me/paths';
const USER_SKILLS_PATH = '/api/v1/users/me/skills';

const UNEXPECTED_RESPONSE = 'Unexpected response from the server';

const parseData = <T>(schema: z.ZodType<T>, data: unknown): T => {
  const parsed = schema.safeParse(data);
  if (!parsed.success) {
    throw new ApiError(UNEXPECTED_RESPONSE, 200);
  }
  return parsed.data;
};

export const learningPathsApi = {
  /** Skills with `can_tutor = true`. */
  listSkills: async (): Promise<LearnableSkill[]> =>
    parseData(z.array(learnableSkillSchema), await apiRequest(SKILLS_PATH, { method: 'GET' })),

  /** The signed-in user's `user_path` rows. */
  listUserPaths: async (): Promise<UserPath[]> =>
    parseData(z.array(userPathSchema), await apiRequest(USER_PATHS_PATH, { method: 'GET' })),

  /** The signed-in user's `user_skills` rows. */
  listUserSkills: async (): Promise<UserSkill[]> =>
    parseData(z.array(userSkillSchema), await apiRequest(USER_SKILLS_PATH, { method: 'GET' })),
};
