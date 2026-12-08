import type { TaskDefinition } from '../schemas/taskSchemas';
import { buildTaskIntro } from '../utils/taskIntro';
import {
  StyledAboutSection,
  StyledChallengeSection,
  StyledChallengeTitle,
  StyledLabel,
  StyledSectionTitle,
  StyledTaskBrief,
  StyledText,
} from './TaskBrief.styles';

export interface TaskBriefProps {
  /** The task definition, or null when the task has none. */
  definition: TaskDefinition | null;
  conceptName: string;
  conceptDescription: string;
}

/** All values render as plain text; none is parsed as HTML or markdown. */
export const TaskBrief = ({ definition, conceptName, conceptDescription }: TaskBriefProps) => {
  if (!definition) {
    return (
      <StyledTaskBrief>
        <StyledAboutSection aria-labelledby="task-brief-concept">
          <StyledSectionTitle id="task-brief-concept">{conceptName}</StyledSectionTitle>
          <StyledText>{conceptDescription}</StyledText>
        </StyledAboutSection>
      </StyledTaskBrief>
    );
  }
  return (
    <StyledTaskBrief>
      <StyledAboutSection aria-labelledby="task-brief-about">
        <StyledSectionTitle id="task-brief-about">About this task</StyledSectionTitle>
        <StyledText>{buildTaskIntro(definition, conceptName)}</StyledText>
      </StyledAboutSection>
      <StyledChallengeSection aria-labelledby="task-brief-challenge">
        <StyledSectionTitle id="task-brief-challenge">Your Challenge</StyledSectionTitle>
        <StyledChallengeTitle>{definition.title}</StyledChallengeTitle>
        <StyledLabel>Question</StyledLabel>
        <StyledText>{definition.question}</StyledText>
        <StyledLabel>Expected outcome</StyledLabel>
        <StyledText>{definition.expected_outcome}</StyledText>
        <StyledLabel>Description</StyledLabel>
        <StyledText>{definition.description}</StyledText>
      </StyledChallengeSection>
    </StyledTaskBrief>
  );
};
