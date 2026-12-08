import type { DashboardStats } from '../schemas/dashboardSchemas';
import { StyledStat, StyledStatLabel, StyledStatsGrid, StyledStatValue } from './StatsGrid.styles';

export interface StatsGridProps {
  stats: DashboardStats;
}

export const StatsGrid = ({ stats }: StatsGridProps) => {
  const items = [
    { label: 'Active Learning Paths', value: stats.active_paths },
    { label: 'Completed Tasks', value: stats.completed_tasks },
    { label: 'Remaining Tasks', value: stats.remaining_tasks },
    { label: 'Completed Learning Paths', value: stats.completed_paths },
  ];
  return (
    <StyledStatsGrid aria-label="Learning statistics">
      {items.map((item) => (
        <StyledStat key={item.label}>
          <StyledStatValue>{item.value}</StyledStatValue>
          <StyledStatLabel>{item.label}</StyledStatLabel>
        </StyledStat>
      ))}
    </StyledStatsGrid>
  );
};
