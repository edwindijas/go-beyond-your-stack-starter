import { z } from 'zod';
import { ApiError, apiRequest } from '@/features/auth';
import {
  gapAnalysisSchema,
  targetSkillsSchema,
  type GapAnalysis,
  type TargetSkill,
} from '../schemas/skillGapSchemas';

const GAP_ANALYSIS_PATH = '/api/v1/learning-paths/gap-analysis';
const SKILLS_PATH = '/api/v1/learning-paths/skills';
const UNEXPECTED_RESPONSE = 'Unexpected response from the server';

const parseData = <T>(schema: z.ZodType<T>, data: unknown): T => {
  const parsed = schema.safeParse(data);
  if (!parsed.success) {
    throw new ApiError(UNEXPECTED_RESPONSE, 200);
  }
  return parsed.data;
};

export const skillGapApi = {
  /** The gap analysis of the signed-in user for one target skill. */
  getGapAnalysis: async (targetSkillId: number): Promise<GapAnalysis> =>
    parseData(
      gapAnalysisSchema,
      await apiRequest(
        `${GAP_ANALYSIS_PATH}?target_skill_id=${encodeURIComponent(targetSkillId)}`,
        {
          method: 'GET',
        },
      ),
    ),

  /** Skills that can be chosen as the target. */
  listTargetSkills: async (): Promise<TargetSkill[]> =>
    parseData(targetSkillsSchema, await apiRequest(SKILLS_PATH, { method: 'GET' })),
};
