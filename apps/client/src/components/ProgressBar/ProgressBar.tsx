import { StyledFill, StyledTrack } from './ProgressBar.styles';

export interface ProgressBarProps {
  /** Progress from 0 to 100. Values outside the range are clamped. */
  percent: number;
  /** Accessible name of the bar, for example "Python progress". */
  label: string;
}

const clamp = (n: number): number => (Number.isFinite(n) ? Math.min(100, Math.max(0, n)) : 0);

/** Horizontal bar that shows how far something has progressed. */
export const ProgressBar = ({ percent, label }: ProgressBarProps) => {
  const value = clamp(percent);
  return (
    <StyledTrack
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(value)}
    >
      <StyledFill $percent={value} />
    </StyledTrack>
  );
};
