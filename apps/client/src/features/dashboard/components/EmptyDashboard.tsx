import { Card } from '@/components/Card';
import { LEARNING_PATHS_ROUTE } from '../utils/routes';
import { ActionLink } from './ActionLink';
import { StyledEmpty, StyledEmptyText, StyledEmptyTitle } from './EmptyDashboard.styles';
import { LearningIllustration } from './LearningIllustration';

/** Shown when the user has no learning paths. */
export const EmptyDashboard = () => (
  <Card>
    <StyledEmpty aria-labelledby="empty-dashboard-title">
      <LearningIllustration />
      <StyledEmptyTitle id="empty-dashboard-title">
        Your learning journey starts here.
      </StyledEmptyTitle>
      <StyledEmptyText>
        Create learning paths based on the skills you have and the goals you want to reach. Each
        path breaks a skill into tasks you can complete one at a time.
      </StyledEmptyText>
      <ActionLink to={LEARNING_PATHS_ROUTE}>Explore Learning Paths</ActionLink>
    </StyledEmpty>
  </Card>
);
