import { Card } from '@/components/Card';
import type { DashboardPath } from '../schemas/dashboardSchemas';
import { plural } from '../utils/format';
import { goToTasksRoute } from '../utils/selectors';
import { ActionLink } from './ActionLink';
import {
  StyledContinue,
  StyledContinueBody,
  StyledContinueText,
  StyledContinueTitle,
} from './ContinueLearning.styles';

export interface ContinueLearningProps {
  /** The path to pick up: the most recently worked on active path. */
  path: DashboardPath;
}

export const ContinueLearning = ({ path }: ContinueLearningProps) => {
  const remaining = path.total_tasks - path.completed_tasks;
  const body =
    path.status === 'not_started'
      ? `Start ${path.skill.name} with your first task. ${plural(remaining, 'task')} to go.`
      : `Pick up ${path.skill.name}. ${plural(remaining, 'task')} left.`;
  return (
    <Card>
      <StyledContinue aria-labelledby="continue-learning-title">
        <StyledContinueText>
          <StyledContinueTitle id="continue-learning-title">Continue learning</StyledContinueTitle>
          <StyledContinueBody>{body}</StyledContinueBody>
        </StyledContinueText>
        <ActionLink to={goToTasksRoute(path)}>
          {path.status === 'not_started' ? 'Start learning' : 'Resume'}
        </ActionLink>
      </StyledContinue>
    </Card>
  );
};
