import type { LearnableSkill, UserPath, UserSkill } from '../schemas/learningPathsSchemas';

export interface SplitSkills {
  /** The user's own paths, one per skill, in the order given. */
  continueLearning: UserPath[];
  /** Learnable skills the user has neither started nor already holds. */
  explore: LearnableSkill[];
}

/**
 * Splits the data into the two page sections. A skill never appears in both,
 * and a skill appears at most once in each.
 */
export const splitSkills = (
  skills: readonly LearnableSkill[],
  paths: readonly UserPath[],
  userSkills: readonly UserSkill[],
): SplitSkills => {
  const startedSkillIds = new Set<number>();
  const continueLearning: UserPath[] = [];
  for (const path of paths) {
    if (!startedSkillIds.has(path.skill.id)) {
      startedSkillIds.add(path.skill.id);
      continueLearning.push(path);
    }
  }

  const heldSkillIds = new Set(userSkills.map((s) => s.skill.id));
  const seen = new Set<number>();
  const explore: LearnableSkill[] = [];
  for (const skill of skills) {
    if (startedSkillIds.has(skill.id) || heldSkillIds.has(skill.id) || seen.has(skill.id)) {
      continue;
    }
    seen.add(skill.id);
    explore.push(skill);
  }
  return { continueLearning, explore };
};
