import { useParams } from 'react-router';
import { DetailStatus } from '../components/DetailStatus';
import { LearningPathDetail } from '../components/LearningPathDetail';
import { useUserPaths } from '../hooks/useUserPaths';
import { parseId } from '../utils/parseId';

/** `/learning-path/user/:userPathId`, where `userPathId` is a `user_path.id`. */
export function UserPathDetailPage() {
  const { userPathId } = useParams();
  const paths = useUserPaths();
  const id = parseId(userPathId);
  const path = id === null ? undefined : paths.data?.find((p) => p.id === id);

  if (!path) {
    return (
      <DetailStatus
        isPending={paths.isPending}
        isError={paths.isError}
        errorMessage={paths.error?.message}
        onRetry={() => void paths.refetch()}
      />
    );
  }
  return <LearningPathDetail name={path.skill.name} type={path.skill.type} mode="existing" />;
}
