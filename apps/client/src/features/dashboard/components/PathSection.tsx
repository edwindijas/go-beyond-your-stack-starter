import type { DashboardPath } from '../schemas/dashboardSchemas';
import { PathCard } from './PathCard';
import { StyledPathGrid, StyledSection, StyledSectionTitle } from './PathSection.styles';

export interface PathSectionProps {
  id: string;
  title: string;
  paths: readonly DashboardPath[];
  showTasksButton: boolean;
}

export const PathSection = ({ id, title, paths, showTasksButton }: PathSectionProps) => (
  <StyledSection aria-labelledby={id}>
    <StyledSectionTitle id={id}>{title}</StyledSectionTitle>
    <StyledPathGrid>
      {paths.map((path) => (
        <PathCard key={path.id} path={path} showTasksButton={showTasksButton} />
      ))}
    </StyledPathGrid>
  </StyledSection>
);
