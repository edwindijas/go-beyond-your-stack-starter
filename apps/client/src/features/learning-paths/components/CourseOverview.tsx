import type { Overview } from '../schemas/overviewSchemas';
import {
  StyledDescription,
  StyledFact,
  StyledFactLabel,
  StyledFactValue,
  StyledFacts,
  StyledPanel,
  StyledPanelTitle,
} from './CourseOverview.styles';

export interface CourseOverviewProps {
  course: Overview['course'];
  targetSkill: string;
}

export const CourseOverview = ({ course, targetSkill }: CourseOverviewProps) => (
  <StyledPanel aria-labelledby="course-overview-title">
    <StyledPanelTitle id="course-overview-title">Course overview</StyledPanelTitle>
    <StyledDescription>{course.description}</StyledDescription>
    <StyledFacts>
      <StyledFact>
        <StyledFactLabel>Target skill</StyledFactLabel>
        <StyledFactValue>{targetSkill}</StyledFactValue>
      </StyledFact>
      <StyledFact>
        <StyledFactLabel>Difficulty</StyledFactLabel>
        <StyledFactValue>{course.difficulty}</StyledFactValue>
      </StyledFact>
      <StyledFact>
        <StyledFactLabel>Scope</StyledFactLabel>
        <StyledFactValue>
          {course.scope.tasks} tasks, {course.scope.concepts} concepts
        </StyledFactValue>
      </StyledFact>
      <StyledFact>
        <StyledFactLabel>Estimated time</StyledFactLabel>
        <StyledFactValue>{course.scope.estimated_minutes} min</StyledFactValue>
      </StyledFact>
    </StyledFacts>
  </StyledPanel>
);
