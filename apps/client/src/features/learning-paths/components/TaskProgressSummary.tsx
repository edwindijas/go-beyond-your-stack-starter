import type { Progress } from '../schemas/overviewSchemas';
import {
  StyledFill,
  StyledMuted,
  StyledNotice,
  StyledStat,
  StyledStatLabel,
  StyledStats,
  StyledStatValue,
  StyledSummary,
  StyledSummaryTitle,
  StyledTrack,
} from './TaskProgressSummary.styles';
import { formatDate } from './taskLabels';

export interface TaskProgressSummaryProps {
  pathName: string;
  progress: Progress;
}

const clamp = (n: number): number => Math.min(100, Math.max(0, Math.round(n)));

export const TaskProgressSummary = ({ pathName, progress }: TaskProgressSummaryProps) => {
  const percent = clamp(progress.progress_percentage);
  const lastActivity = formatDate(progress.last_activity_at);
  const isEmpty = progress.total_tasks === 0;
  const isCompleted = !isEmpty && progress.remaining_tasks === 0;
  return (
    <StyledSummary aria-label="Progress summary">
      <StyledSummaryTitle>{pathName}</StyledSummaryTitle>
      <StyledTrack
        role="progressbar"
        aria-label="Path completion"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={percent}
      >
        <StyledFill $percent={percent} />
      </StyledTrack>
      <StyledStats>
        <StyledStat>
          <StyledStatLabel>Completion</StyledStatLabel>
          <StyledStatValue>{percent}%</StyledStatValue>
        </StyledStat>
        <StyledStat>
          <StyledStatLabel>Total tasks</StyledStatLabel>
          <StyledStatValue>{progress.total_tasks}</StyledStatValue>
        </StyledStat>
        <StyledStat>
          <StyledStatLabel>Completed</StyledStatLabel>
          <StyledStatValue>{progress.completed_tasks}</StyledStatValue>
        </StyledStat>
        <StyledStat>
          <StyledStatLabel>Upcoming</StyledStatLabel>
          <StyledStatValue>{progress.remaining_tasks}</StyledStatValue>
        </StyledStat>
      </StyledStats>
      {lastActivity && <StyledMuted>Last activity: {lastActivity}</StyledMuted>}
      {isCompleted && <StyledNotice role="status">All tasks completed. Well done!</StyledNotice>}
      {isEmpty && <StyledMuted>This path has no tasks yet.</StyledMuted>}
    </StyledSummary>
  );
};
