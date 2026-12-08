import {
  StyledBackLink,
  StyledBreadcrumb,
  StyledCompletedIndicator,
  StyledConceptName,
  StyledDescription,
  StyledLessonHeader,
  StyledMeta,
} from './LessonHeader.styles';

export interface LessonHeaderProps {
  userPathId: number;
  pathName: string;
  conceptName: string;
  conceptDescription: string;
  level: string;
  /** Null when the task has no definition; the duration is then omitted. */
  estimatedMinutes: number | null;
  completed: boolean;
}

export const LessonHeader = ({
  userPathId,
  pathName,
  conceptName,
  conceptDescription,
  level,
  estimatedMinutes,
  completed,
}: LessonHeaderProps) => (
  <StyledLessonHeader>
    <StyledBackLink to={`/learning-path/user/${userPathId}`}>Back to Learning Path</StyledBackLink>
    <nav aria-label="Breadcrumb">
      <StyledBreadcrumb>
        <li>Learning Path</li>
        <li>{pathName}</li>
        <li aria-current="page">{conceptName}</li>
      </StyledBreadcrumb>
    </nav>
    <StyledConceptName>{conceptName}</StyledConceptName>
    <StyledDescription>{conceptDescription}</StyledDescription>
    <StyledMeta aria-label="Task details">
      <li>Level: {level}</li>
      {estimatedMinutes !== null && <li>{estimatedMinutes} min</li>}
    </StyledMeta>
    {completed && <StyledCompletedIndicator role="status">Completed</StyledCompletedIndicator>}
  </StyledLessonHeader>
);
