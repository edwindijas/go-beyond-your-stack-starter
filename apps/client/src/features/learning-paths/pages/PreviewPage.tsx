import { useState } from 'react';
import { Navigate, useNavigate, useParams } from 'react-router';
import { ApiError } from '@/features/auth';
import { PathNotFound } from '../components/PathNotFound';
import { OverviewView } from '../components/OverviewView';
import { QueryError } from '../components/QueryError';
import { SkillGridSkeleton } from '../components/SkillGridSkeleton';
import { usePreview } from '../hooks/usePreview';
import { useStartPath } from '../hooks/useStartPath';
import { useUserPaths } from '../hooks/useUserPaths';
import { parseId } from '../utils/parseId';
import { taskRoute, userPathRoute } from '../utils/paths';

const START_FAILED = 'We could not start this learning path. Please try again.';

/** `/learning-path/path/:skillId`, where `skillId` is a `skills.id`. */
export function PreviewPage() {
  const { skillId } = useParams();
  const id = parseId(skillId);
  const preview = usePreview(id);
  const userPaths = useUserPaths();
  const start = useStartPath();
  const navigate = useNavigate();
  const [confirmation, setConfirmation] = useState<string | null>(null);
  const [startError, setStartError] = useState<string | null>(null);

  if (id === null) return <PathNotFound />;

  const existing = userPaths.data?.find((p) => p.skill.id === id);
  // A start refreshes the user paths. This page then navigates to the task itself, so skip the redirect.
  if (existing && !start.isPending && !start.isSuccess) {
    return <Navigate to={userPathRoute(existing.id)} replace />;
  }

  if (preview.isPending) return <SkillGridSkeleton />;
  if (preview.isError) {
    if (preview.error instanceof ApiError && preview.error.status === 404) return <PathNotFound />;
    return <QueryError message={preview.error.message} onRetry={() => void preview.refetch()} />;
  }

  const onAction = async () => {
    if (start.isPending) return;
    setStartError(null);
    try {
      const result = await start.mutateAsync(id);
      const noun = result.task_count === 1 ? 'task' : 'tasks';
      setConfirmation(`Your learning path is ready with ${result.task_count} ${noun}.`);
      void navigate(
        result.next_task_id !== null
          ? taskRoute(result.path.id, result.next_task_id)
          : userPathRoute(result.path.id),
      );
    } catch {
      setConfirmation(null);
      setStartError(START_FAILED);
    }
  };

  return (
    <OverviewView
      overview={preview.data}
      pending={start.isPending}
      confirmation={confirmation}
      errorMessage={startError}
      onAction={() => void onAction()}
      onReview={() => undefined}
    />
  );
}
