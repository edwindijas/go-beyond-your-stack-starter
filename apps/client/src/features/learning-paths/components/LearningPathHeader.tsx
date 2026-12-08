import type { Overview } from '../schemas/overviewSchemas';
import { StyledHeader, StyledSubtitle, StyledTitle } from './LearningPathHeader.styles';

export interface LearningPathHeaderProps {
  course: Overview['course'];
  targetSkill: string;
}

export const LearningPathHeader = ({ course, targetSkill }: LearningPathHeaderProps) => (
  <StyledHeader>
    <StyledTitle>{course.name}</StyledTitle>
    <StyledSubtitle>
      Target skill: {targetSkill}
      {course.language ? ` · ${course.language}` : ''}
    </StyledSubtitle>
  </StyledHeader>
);
