export type SkillLevel = 'basic' | 'intermediate' | 'advanced';

export interface SkillLevelOption {
  value: SkillLevel;
  label: string;
}

export const skillLevels: readonly SkillLevelOption[] = [
  { value: 'basic', label: 'Basic' },
  { value: 'intermediate', label: 'Intermediate' },
  { value: 'advanced', label: 'Advanced' },
];
