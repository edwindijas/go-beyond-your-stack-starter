import { Card } from '@/components/Card';
import { Text } from '@/components/Text';
import { LogoutButton } from '@/features/auth';
import { StyledActions } from './DashboardPage.styles';

export function DashboardPage() {
  return (
    <Card>
      <Text variant="heading" as="h1">
        Hello world
      </Text>
      <StyledActions>
        <LogoutButton />
      </StyledActions>
    </Card>
  );
}
