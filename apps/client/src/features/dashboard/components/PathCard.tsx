import type { MouseEvent } from 'react';
import { useNavigate } from 'react-router';
import { ProgressBar } from '@/components/ProgressBar';
import type { DashboardPath } from '../schemas/dashboardSchemas';
import { formatLastActivity } from '../utils/format';
import { pathOverviewRoute } from '../utils/routes';
import { goToTasksRoute } from '../utils/selectors';
import {
  StyledPathAction,
  StyledPathCard,
  StyledPathDescription,
  StyledPathHeader,
  StyledPathLink,
  StyledPathMeta,
  StyledPathTitle,
  StyledProgressRow,
  StyledSkillType,
} from './PathCard.styles';
import { StatusBadge } from './StatusBadge';

export interface PathCardProps {
  path: DashboardPath;
  /** Active paths offer a "Go to Tasks" button; completed ones do not. */
  showTasksButton: boolean;
}

export const PathCard = ({ path, showTasksButton }: PathCardProps) => {
  const navigate = useNavigate();
  const percent = Math.round(path.progress_percentage);
  const overview = pathOverviewRoute(path.id);
  const titleId = `path-title-${path.id}`;

  // The whole card opens the overview. Clicks on the link or the button inside
  // it do their own navigation and must not trigger this one as well.
  const openOverview = (event: MouseEvent<HTMLElement>) => {
    if ((event.target as HTMLElement).closest('a, button')) return;
    void navigate(overview);
  };

  const goToTasks = (event: MouseEvent<HTMLButtonElement>) => {
    event.stopPropagation();
    void navigate(goToTasksRoute(path));
  };

  return (
    <StyledPathCard onClick={openOverview} data-testid={`path-card-${path.id}`}>
      <StyledPathHeader>
        <div>
          <StyledPathTitle id={titleId}>
            <StyledPathLink to={overview}>{path.skill.name}</StyledPathLink>
          </StyledPathTitle>
          <StyledSkillType>{path.skill.type}</StyledSkillType>
        </div>
        <StatusBadge status={path.status} />
      </StyledPathHeader>
      <StyledPathDescription>{path.description}</StyledPathDescription>
      <div>
        <StyledProgressRow>
          <span>
            {path.completed_tasks} of {path.total_tasks} tasks
          </span>
          <strong>{percent}%</strong>
        </StyledProgressRow>
        <ProgressBar percent={path.progress_percentage} label={`${path.skill.name} progress`} />
      </div>
      <StyledPathMeta>Last activity: {formatLastActivity(path.last_activity_at)}</StyledPathMeta>
      {showTasksButton && (
        <StyledPathAction type="button" onClick={goToTasks} aria-describedby={titleId}>
          Go to Tasks
        </StyledPathAction>
      )}
    </StyledPathCard>
  );
};
