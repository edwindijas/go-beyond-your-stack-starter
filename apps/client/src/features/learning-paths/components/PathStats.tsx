import type { Overview } from '../schemas/overviewSchemas';
import { formatMinutes } from '../utils/formatMinutes';
import {
  StyledNote,
  StyledStat,
  StyledStatLabel,
  StyledStatNote,
  StyledStats,
  StyledStatValue,
} from './PathStats.styles';

export interface PathStatsProps {
  overview: Pick<Overview, 'course' | 'analysis' | 'path'>;
}

/**
 * The size of the personalised plan. Tasks and time exist only after the path
 * starts, so a preview shows the analysis counts alone. The task count is the
 * number of generated tasks, not the number of concepts in the catalogue.
 */
export const PathStats = ({ overview }: PathStatsProps) => {
  const { course, analysis, path } = overview;
  const started = path !== null;
  const shortened = course.scope.original_minutes > course.scope.estimated_minutes;
  return (
    <>
      <StyledStats aria-label="Learning plan">
        {started && (
          <>
            <StyledStat>
              <StyledStatLabel>Learning tasks</StyledStatLabel>
              <StyledStatValue>{course.scope.tasks}</StyledStatValue>
            </StyledStat>
            <StyledStat>
              <StyledStatLabel>Estimated time</StyledStatLabel>
              <StyledStatValue>{formatMinutes(course.scope.estimated_minutes)}</StyledStatValue>
              {shortened && (
                <StyledStatNote>
                  Shortened from {formatMinutes(course.scope.original_minutes)}
                </StyledStatNote>
              )}
            </StyledStat>
          </>
        )}
        <StyledStat>
          <StyledStatLabel>Skills to adapt</StyledStatLabel>
          <StyledStatValue>{analysis.summary.adapt}</StyledStatValue>
        </StyledStat>
        <StyledStat>
          <StyledStatLabel>New skills</StyledStatLabel>
          <StyledStatValue>{analysis.summary.new}</StyledStatValue>
        </StyledStat>
      </StyledStats>
      {!started && !analysis.complete && (
        <StyledNote>
          Learning tasks and the estimated time are created from this analysis when you start.
        </StyledNote>
      )}
    </>
  );
};
