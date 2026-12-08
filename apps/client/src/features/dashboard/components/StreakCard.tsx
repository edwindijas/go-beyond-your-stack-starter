import { Card } from '@/components/Card';
import type { Streak } from '../schemas/dashboardSchemas';
import { plural } from '../utils/format';
import {
  StyledStreak,
  StyledStreakFigure,
  StyledStreakLabel,
  StyledStreakMessage,
  StyledStreakNumbers,
  StyledStreakTitle,
  StyledStreakValue,
} from './StreakCard.styles';
import { WeeklyActivity } from './WeeklyActivity';

export interface StreakCardProps {
  streak: Streak;
}

/** What the streak means for the user right now. */
export const streakMessage = (s: Streak): string => {
  if (s.current > 0 && s.active_today) return "You've learned today. Keep it going!";
  if (s.current > 0) return 'Complete a task today to keep your streak alive.';
  if (s.longest > 0) return 'Your streak has ended. Complete a task today to start a new one.';
  return 'Complete your first task to start a learning streak.';
};

export const StreakCard = ({ streak }: StreakCardProps) => (
  <Card>
    <StyledStreak aria-labelledby="streak-title">
      <StyledStreakTitle id="streak-title">Learning streak</StyledStreakTitle>
      <StyledStreakNumbers>
        <StyledStreakFigure>
          <StyledStreakValue data-testid="current-streak">{streak.current}</StyledStreakValue>
          <StyledStreakLabel>Current streak ({plural(streak.current, 'day')})</StyledStreakLabel>
        </StyledStreakFigure>
        <StyledStreakFigure>
          <StyledStreakValue data-testid="longest-streak">{streak.longest}</StyledStreakValue>
          <StyledStreakLabel>Longest streak ({plural(streak.longest, 'day')})</StyledStreakLabel>
        </StyledStreakFigure>
      </StyledStreakNumbers>
      <WeeklyActivity week={streak.week} today={streak.today} />
      <StyledStreakMessage>{streakMessage(streak)}</StyledStreakMessage>
    </StyledStreak>
  </Card>
);
