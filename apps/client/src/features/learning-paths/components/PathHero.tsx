import type { Overview } from '../schemas/overviewSchemas';
import { LISTING_ROUTE } from '../utils/paths';
import {
  StyledAssistantButton,
  StyledBackLink,
  StyledChip,
  StyledChips,
  StyledDescription,
  StyledHero,
  StyledIcon,
  StyledTitle,
  StyledTitleRow,
  StyledTopRow,
} from './PathHero.styles';

export interface PathHeroProps {
  course: Overview['course'];
  /** Shown when the assistant is collapsed, to open it again. */
  onOpenAssistant?: () => void;
}

/** Name, description, language and difficulty of the learning path, with the way back. */
export const PathHero = ({ course, onOpenAssistant }: PathHeroProps) => (
  <StyledHero>
    <StyledTopRow>
      <StyledBackLink to={LISTING_ROUTE}>← Back to Learning Paths</StyledBackLink>
      {onOpenAssistant && (
        <StyledAssistantButton type="button" onClick={onOpenAssistant}>
          Ask the AI assistant
        </StyledAssistantButton>
      )}
    </StyledTopRow>
    <StyledTitleRow>
      <StyledIcon aria-hidden="true">{course.name.slice(0, 2)}</StyledIcon>
      <div>
        <StyledTitle>{course.name}</StyledTitle>
        <StyledChips aria-label="Learning path details">
          {course.language && <StyledChip>{course.language}</StyledChip>}
          {course.difficulty && <StyledChip>Difficulty: {course.difficulty}</StyledChip>}
        </StyledChips>
      </div>
    </StyledTitleRow>
    <StyledDescription>{course.description}</StyledDescription>
  </StyledHero>
);
