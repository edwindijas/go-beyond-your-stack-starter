import type { Overview } from '../schemas/overviewSchemas';
import { LISTING_ROUTE } from '../utils/paths';
import { CourseOverview } from './CourseOverview';
import { LearningPathHeader } from './LearningPathHeader';
import { LearningProgress } from './LearningProgress';
import { PrimaryAction } from './PrimaryAction';
import { SkillGapOverview } from './SkillGapOverview';
import {
  StyledBackLink,
  StyledColumns,
  StyledConfirmation,
  StyledInlineError,
  StyledNotice,
  StyledPage,
  StyledStack,
} from './OverviewView.styles';

export interface OverviewViewProps {
  overview: Overview;
  pending?: boolean;
  /** Shown after a successful start. */
  confirmation?: string | null;
  /** Inline message after a failed start or review. */
  errorMessage?: string | null;
  onAction: () => void;
  onReview: () => void;
}

/** Shared body of the preview and overview pages. */
export const OverviewView = ({
  overview,
  pending = false,
  confirmation,
  errorMessage,
  onAction,
  onReview,
}: OverviewViewProps) => {
  const targetSkill = overview.gap.target_skill.name;
  const nothingToStart = overview.action === 'start' && overview.gap.empty;
  return (
    <StyledPage>
      <StyledBackLink to={LISTING_ROUTE}>← Back to Learning Paths</StyledBackLink>
      <LearningPathHeader course={overview.course} targetSkill={targetSkill} />
      <StyledColumns>
        <StyledStack>
          <CourseOverview course={overview.course} targetSkill={targetSkill} />
          <LearningProgress progress={overview.progress} stage={overview.stage} />
          {nothingToStart ? (
            <StyledNotice role="status">
              There is nothing to learn for this skill, so no learning path can be started.
            </StyledNotice>
          ) : (
            <PrimaryAction
              action={overview.action}
              pending={pending}
              onAction={onAction}
              onReview={onReview}
            />
          )}
          {confirmation && <StyledConfirmation role="status">{confirmation}</StyledConfirmation>}
          {errorMessage && <StyledInlineError role="alert">{errorMessage}</StyledInlineError>}
        </StyledStack>
        <StyledStack>
          <SkillGapOverview gap={overview.gap} />
        </StyledStack>
      </StyledColumns>
    </StyledPage>
  );
};
