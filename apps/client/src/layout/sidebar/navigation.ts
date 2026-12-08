import type { ComponentType } from 'react';
import { AssessmentsIcon, OverviewIcon, PathsIcon, ProgressIcon, SkillsIcon } from '../icons';

export interface NavEntry {
  label: string;
  to: string;
  Icon: ComponentType;
}

export const navEntries: readonly NavEntry[] = [
  { label: 'Overview', to: '/dashboard', Icon: OverviewIcon },
  { label: 'Learning Paths', to: '/learning-paths', Icon: PathsIcon },
  { label: 'Skill Gap', to: '/skill-gap', Icon: SkillsIcon },
  { label: 'Assessments', to: '/assessments', Icon: AssessmentsIcon },
  { label: 'Progress', to: '/progress', Icon: ProgressIcon },
];
