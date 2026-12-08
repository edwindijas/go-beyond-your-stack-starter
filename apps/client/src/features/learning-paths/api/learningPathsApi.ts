import { z } from 'zod';

import { ApiError, apiRequest, jsonRequest } from '@/features/auth';
import {
  learnableSkillSchema,
  userPathSchema,
  userSkillSchema,
  type LearnableSkill,
  type UserPath,
  type UserSkill,
} from '../schemas/learningPathsSchemas';

import {
  overviewSchema,
  progressViewSchema,
  startResultSchema,
  taskItemSchema,
  taskOverviewSchema,
  type Overview,
  type ProgressView,
  type StartResult,
  type TaskItem,
  type TaskOverview,
} from '../schemas/overviewSchemas';
import { questionSchema, verdictSchema, type Question, type Verdict } from '../schemas/quizSchemas';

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
  /** Idempotent start of a path for a skill. */
  startPath: async (skillId: number): Promise<StartResult> =>
    parseData(
      startResultSchema,
      await jsonRequest('POST', USER_PATHS_PATH, { target_skill_id: skillId }),
    ),
  /** Overview of a skill the user has not started. */
  getPreview: async (skillId: number): Promise<Overview> =>
    parseData(
      overviewSchema,
      await apiRequest(`${USER_PATHS_PATH}/preview?skill_id=${skillId}`, { method: 'GET' }),
    ),
  getOverview: async (pathId: number): Promise<Overview> =>
    parseData(
      overviewSchema,
      await apiRequest(`${USER_PATHS_PATH}/${pathId}/overview`, { method: 'GET' }),
    ),
  listTasks: async (pathId: number): Promise<TaskItem[]> =>
    parseData(
      z.array(taskItemSchema),
      await apiRequest(`${USER_PATHS_PATH}/${pathId}/tasks`, { method: 'GET' }),
    ),
  getProgress: async (pathId: number): Promise<ProgressView> =>
    parseData(
      progressViewSchema,
      await apiRequest(`${USER_PATHS_PATH}/${pathId}/progress`, { method: 'GET' }),
    ),
  getTaskOverview: async (pathId: number, taskId: number): Promise<TaskOverview> =>
    parseData(
      taskOverviewSchema,
      await apiRequest(`${USER_PATHS_PATH}/${pathId}/tasks/${taskId}/overview`, {
        method: 'GET',
      }),
    ),
  getQuestion: async (pathId: number, taskId: number): Promise<Question> =>
    parseData(
      questionSchema,
      await apiRequest(`${USER_PATHS_PATH}/${pathId}/tasks/${taskId}/question`, {
        method: 'GET',
      }),
    ),
  submitAnswer: async (pathId: number, taskId: number, optionId: string): Promise<Verdict> =>
    parseData(
      verdictSchema,
      await jsonRequest('POST', `${USER_PATHS_PATH}/${pathId}/tasks/${taskId}/answer`, {
        option_id: optionId,
      }),
    ),
};
