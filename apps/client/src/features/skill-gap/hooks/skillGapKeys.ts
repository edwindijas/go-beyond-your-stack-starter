export const skillGapKeys = {
  targetSkills: ['skill-gap', 'target-skills'] as const,
  analysis: (targetSkillId: number | undefined) =>
    ['skill-gap', 'analysis', targetSkillId] as const,
};
