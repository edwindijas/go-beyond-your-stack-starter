import type { WeekDay } from '../schemas/dashboardSchemas';
import { weekdayLabel } from '../utils/format';
import { StyledDay, StyledDayMark, StyledWeek } from './WeeklyActivity.styles';

export interface WeeklyActivityProps {
  week: readonly WeekDay[];
  /** `YYYY-MM-DD` of today, which is outlined. */
  today: string;
}

/** The days of the current week on which the user completed a task. */
export const WeeklyActivity = ({ week, today }: WeeklyActivityProps) => (
  <StyledWeek aria-label="Weekly learning activity">
    {week.map((day) => {
      const label = weekdayLabel(day.date);
      return (
        <StyledDay
          key={day.date}
          aria-label={`${label}: ${day.active ? 'learned' : 'no learning'}`}
          aria-current={day.date === today ? 'date' : undefined}
        >
          <StyledDayMark $active={day.active} $today={day.date === today} aria-hidden="true">
            {day.active ? '✓' : ''}
          </StyledDayMark>
          <span aria-hidden="true">{label}</span>
        </StyledDay>
      );
    })}
  </StyledWeek>
);
