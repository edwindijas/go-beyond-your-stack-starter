import {
  StyledCounts,
  StyledFill,
  StyledPercent,
  StyledProgress,
  StyledProgressHeader,
  StyledTrack,
} from './ProgressBar.styles';

export interface ProgressBarProps {
  percent: number;
  completed: number;
  remaining: number;
}

const clamp = (n: number): number => Math.min(100, Math.max(0, Math.round(n)));

export const ProgressBar = ({ percent, completed, remaining }: ProgressBarProps) => {
  const value = clamp(percent);
  return (
    <StyledProgress>
      <StyledProgressHeader>
        <span>Progress</span>
        <StyledPercent>{value}%</StyledPercent>
      </StyledProgressHeader>
      <StyledTrack
        role="progressbar"
        aria-label="Learning progress"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={value}
      >
        <StyledFill $percent={value} />
      </StyledTrack>
      <StyledCounts>
        <span>Completed: {completed} concepts</span>
        <span>Remaining: {remaining} concepts</span>
      </StyledCounts>
    </StyledProgress>
  );
};
