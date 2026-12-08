import { StyledHeader, StyledNote, StyledTitle } from './AssistantHeader.styles';

export interface AssistantHeaderProps {
  /** Id for the heading, so the panel can be labelled by it. */
  titleId: string;
}

/** Title of the panel, with the note that the chat is not saved. */
export const AssistantHeader = ({ titleId }: AssistantHeaderProps) => (
  <StyledHeader>
    <StyledTitle id={titleId}>AI Learning Assistant</StyledTitle>
    <StyledNote>Hints and explanations for this task. This chat is not saved.</StyledNote>
  </StyledHeader>
);
