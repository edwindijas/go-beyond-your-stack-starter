import { useMutation, useQueryClient } from '@tanstack/react-query';
import { profileApi } from '../api/profileApi';
import type { AvailableSkill } from '../schemas/profileSchemas';
import { profileKeys } from './profileKeys';

export interface AddSkillsResult {
  added: AvailableSkill[];
  failed: { skill: AvailableSkill; message: string }[];
}

/**
 * Adds each skill through the existing one-skill endpoint, at the basic level.
 * It resolves with the outcome per skill, so one rejected skill does not hide
 * the ones that were saved.
 */
export const useAddSkills = () => {
  const queryClient = useQueryClient();
  return useMutation<AddSkillsResult, Error, readonly AvailableSkill[]>({
    mutationFn: async (skills) => {
      const settled = await Promise.allSettled(
        skills.map((skill) => profileApi.addSkill({ skill_id: skill.id, skill_level: 'basic' })),
      );
      const result: AddSkillsResult = { added: [], failed: [] };
      settled.forEach((outcome, index) => {
        const skill = skills[index];
        if (outcome.status === 'fulfilled') {
          result.added.push(skill);
        } else {
          const reason: unknown = outcome.reason;
          result.failed.push({
            skill,
            message: reason instanceof Error ? reason.message : 'Could not add this skill.',
          });
        }
      });
      return result;
    },
    onSettled: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: profileKeys.profile }),
        queryClient.invalidateQueries({ queryKey: profileKeys.availableSkills }),
      ]);
    },
  });
};
