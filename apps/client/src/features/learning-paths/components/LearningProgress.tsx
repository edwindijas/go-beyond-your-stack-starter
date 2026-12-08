import type { Overview } from '../schemas/overviewSchemas';
import { ProgressBar } from './ProgressBar';
import { StyledMeta, StyledPanel, StyledPanelTitle } from './LearningProgress.styles';

export interface LearningProgressProps {
  progress: Overview['progress'];
  stage: Overview['stage'];
}

const STAGE_LABELS: Record<Overview['stage'], string> = {
  not_started: 'Not started',
  basic: 'Foundational',
  intermediate: 'Intermediate',
  advanced: 'Advanced',
  completed: 'Completed',
};

export const LearningProgress = ({ progress, stage }: LearningProgressProps) => (
  <StyledPanel aria-labelledby="learning-progress-title">
    <StyledPanelTitle id="learning-progress-title">Learning progress</StyledPanelTitle>
    <ProgressBar
      percent={progress.progress_percentage}
      completed={progress.completed_tasks}
      remaining={progress.remaining_tasks}
    />
    <StyledMeta>Stage: {STAGE_LABELS[stage]}</StyledMeta>
    {progress.last_activity_at && (
      <StyledMeta>
        Last activity: {new Date(progress.last_activity_at).toLocaleDateString()}
      </StyledMeta>
    )}
  </StyledPanel>
);
