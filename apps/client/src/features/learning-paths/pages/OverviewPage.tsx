import { useState } from 'react';
import { useNavigate, useParams } from 'react-router';
import { ApiError } from '@/features/auth';
import { PathNotFound } from '../components/PathNotFound';
import { OverviewView } from '../components/OverviewView';
import { QueryError } from '../components/QueryError';
import { SkillGridSkeleton } from '../components/SkillGridSkeleton';
import { useFirstTask } from '../hooks/useFirstTask';
import { useOverview } from '../hooks/useOverview';
import { taskRoute } from '../utils/paths';
import { parseId } from '../utils/parseId';

/** `/learning-path/user/:userPathId`, where `userPathId` is a `user_path.id`. */
export function OverviewPage() {
  const { userPathId } = useParams();
  const id = parseId(userPathId);
  const query = useOverview(id);
  const firstTask = useFirstTask();
  const navigate = useNavigate();
  const [reviewError, setReviewError] = useState<string | null>(null);

  if (id === null) return <PathNotFound />;
  if (query.isPending) return <SkillGridSkeleton />;
  if (query.isError) {
    if (query.error instanceof ApiError && query.error.status === 404) return <PathNotFound />;
    return <QueryError message={query.error.message} onRetry={() => void query.refetch()} />;
  }

  const overview = query.data;

  /** Continue opens the next task. No task is created. */
  const onAction = () => {
    if (overview.next_task_id !== null) {
      void navigate(taskRoute(id, overview.next_task_id));
    }
  };

  /** Review opens the first task in order. */
  const onReview = async () => {
    setReviewError(null);
    try {
      const task = await firstTask(id);
      if (task) void navigate(taskRoute(id, task.id));
      else setReviewError('This path has no tasks to review.');
    } catch {
      setReviewError('We could not load the tasks. Please try again.');
    }
  };

  return (
    <OverviewView
      overview={overview}
      errorMessage={reviewError}
      onAction={onAction}
      onReview={() => void onReview()}
    />
  );
}
