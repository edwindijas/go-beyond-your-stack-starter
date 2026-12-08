import { Text } from '@/components/Text';
import { useAuth } from '@/features/auth';
import { DashboardError, DashboardSkeleton } from '../components/DashboardState';
import { DashboardView } from '../components/DashboardView';
import { useDashboard } from '../hooks/useDashboard';
import { StyledPage } from './DashboardPage.styles';

/** `/dashboard`: the learning overview of the signed-in user. */
export function DashboardPage() {
  const { user } = useAuth();
  const query = useDashboard();

  const renderBody = () => {
    if (query.isPending) return <DashboardSkeleton />;
    if (query.isError) {
      return <DashboardError message={query.error.message} onRetry={() => void query.refetch()} />;
    }
    return <DashboardView dashboard={query.data} name={user?.first_name || undefined} />;
  };

  return (
    <StyledPage>
      <Text variant="heading" as="h1">
        Overview
      </Text>
      {renderBody()}
    </StyledPage>
  );
}
