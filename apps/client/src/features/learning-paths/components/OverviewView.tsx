import { useState } from 'react';
import { useMediaQuery } from '../hooks/useMediaQuery';
import type { Overview } from '../schemas/overviewSchemas';
import { AssistantDock } from './AssistantDock';
import { LearningProgress } from './LearningProgress';
import { PathHero } from './PathHero';
import { PathStats } from './PathStats';
import { PrimaryAction } from './PrimaryAction';
import { SkillAnalysis } from './SkillAnalysis';
import {
  StyledConfirmation,
  StyledInlineError,
  StyledLayout,
  StyledMain,
  StyledNotice,
  StyledPage,
  StyledPlan,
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
  const desktop = useMediaQuery('(min-width: 1024px)');
  // Until the learner chooses, the assistant is open on wide screens and closed on narrow ones.
  const [choice, setChoice] = useState<boolean | null>(null);
  const assistantOpen = choice ?? desktop;
  const started = overview.path !== null;
  const nothingToLearn = !started && (overview.gap.empty || overview.analysis.complete);
  return (
    <StyledPage>
      <StyledLayout $assistantOpen={assistantOpen}>
        <StyledMain>
          <PathHero
            course={overview.course}
            onOpenAssistant={assistantOpen ? undefined : () => setChoice(true)}
          />
          <StyledPlan aria-label="Your learning plan">
            <PathStats overview={overview} />
            {started && overview.progress.total_tasks > 0 && (
              <LearningProgress progress={overview.progress} stage={overview.stage} />
            )}
            {nothingToLearn ? (
              <StyledNotice role="status">
                Your existing skills already cover this path, so no learning tasks are required.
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
          </StyledPlan>
          <SkillAnalysis analysis={overview.analysis} started={started} />
        </StyledMain>
        <AssistantDock
          skillId={overview.gap.target_skill.id}
          open={assistantOpen}
          onClose={() => setChoice(false)}
        />
      </StyledLayout>
    </StyledPage>
  );
};
