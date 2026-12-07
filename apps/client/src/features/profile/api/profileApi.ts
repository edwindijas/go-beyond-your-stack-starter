import { z } from 'zod';

import { ApiError, apiRequest, jsonRequest } from '@/features/auth';
import {
  availableSkillSchema,
  profileSchema,
  userSkillSchema,
  type AddSkillInput,
  type AvailableSkill,
  type EditProfileValues,
  type Profile,
  type UpdateSkillInput,
  type UserSkillEntry,
} from '../schemas/profileSchemas';

const PROFILE_PATH = '/api/v1/users/me/profile';
const SKILLS_PATH = '/api/v1/users/me/skills';

const UNEXPECTED_RESPONSE = 'Unexpected response from the server';

const parseData = <T>(schema: z.ZodType<T>, data: unknown): T => {
  const parsed = schema.safeParse(data);
  if (!parsed.success) {
    throw new ApiError(UNEXPECTED_RESPONSE, 200);
  }
  return parsed.data;
};

const skillPath = (id: string): string => `${SKILLS_PATH}/${encodeURIComponent(id)}`;

export const profileApi = {
  getProfile: async (): Promise<Profile> =>
    parseData(profileSchema, await apiRequest(PROFILE_PATH, { method: 'GET' })),

  updateProfile: async (values: EditProfileValues): Promise<Profile> =>
    parseData(profileSchema, await jsonRequest('PUT', PROFILE_PATH, values)),

  listAvailableSkills: async (): Promise<AvailableSkill[]> =>
    parseData(
      z.array(availableSkillSchema),
      await apiRequest(`${SKILLS_PATH}/available`, { method: 'GET' }),
    ),

  addSkill: async (input: AddSkillInput): Promise<UserSkillEntry> =>
    parseData(userSkillSchema, await jsonRequest('POST', SKILLS_PATH, input)),

  updateSkill: async (id: string, input: UpdateSkillInput): Promise<UserSkillEntry> =>
    parseData(userSkillSchema, await jsonRequest('PUT', skillPath(id), input)),

  removeSkill: async (id: string): Promise<void> => {
    await apiRequest(skillPath(id), { method: 'DELETE' });
  },
};
