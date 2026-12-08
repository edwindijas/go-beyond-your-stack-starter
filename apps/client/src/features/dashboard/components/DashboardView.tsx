import { Card } from '@/components/Card';
import { Text } from '@/components/Text';
import type { Dashboard } from '../schemas/dashboardSchemas';
import { LEARNING_PATHS_ROUTE } from '../utils/routes';
import { activePaths, completedPaths } from '../utils/selectors';
import { ActionLink } from './ActionLink';
import { ContinueLearning } from './ContinueLearning';
import { EmptyDashboard } from './EmptyDashboard';
import { PathSection } from './PathSection';
import { StatsGrid } from './StatsGrid';
import { StreakCard } from './StreakCard';
import { StyledAllDone, StyledDashboard, StyledEncouragement } from './DashboardView.styles';
import { WelcomeSection } from './WelcomeSection';

export interface DashboardViewProps {
  dashboard: Dashboard;
  name?: string;
}

/**
 * The dashboard for loaded data. It has four states: no paths, paths without
 * completed tasks, learning in progress, and every path completed.
 */
export const DashboardView = ({ dashboard, name }: DashboardViewProps) => {
  const { paths, stats, streak } = dashboard;
  const active = activePaths(paths);
  const completed = completedPaths(paths);
  const first = active[0];

  if (paths.length === 0) {
    return (
      <StyledDashboard>
        <WelcomeSection name={name} subtitle="Track your learning in one place." />
        <EmptyDashboard />
        <StreakCard streak={streak} />
      </StyledDashboard>
    );
  }

  const subtitle = first
    ? 'Here is where your learning stands.'
    : 'You have completed every learning path. Well done.';

  return (
    <StyledDashboard>
      <WelcomeSection name={name} subtitle={subtitle} />
      <StatsGrid stats={stats} />
      {stats.completed_tasks === 0 && first && (
        <StyledEncouragement>
          You have not completed a task yet. Start with one task today to begin your streak.
        </StyledEncouragement>
      )}
      <StreakCard streak={streak} />
      {first && <ContinueLearning path={first} />}
      {active.length > 0 && (
        <PathSection
          id="active-paths"
          title="Active learning paths"
          paths={active}
          showTasksButton
        />
      )}
      {completed.length > 0 && (
        <PathSection
          id="completed-paths"
          title="Completed learning paths"
          paths={completed}
          showTasksButton={false}
        />
      )}
      {!first && (
        <Card>
          <StyledAllDone aria-labelledby="explore-another-title">
            <div>
              <Text variant="heading" as="h2" id="explore-another-title">
                Ready for the next one?
              </Text>
              <Text variant="muted">Explore another learning path to keep your streak going.</Text>
            </div>
            <ActionLink to={LEARNING_PATHS_ROUTE}>Explore Learning Paths</ActionLink>
          </StyledAllDone>
        </Card>
      )}
    </StyledDashboard>
  );
};
