import { useState } from 'react';
import { useParams } from 'react-router';
import { ApiError } from '@/features/auth';
import { QueryError } from '../components/QueryError';
import { QuizModal } from '../components/QuizModal';
import { SkillGridSkeleton } from '../components/SkillGridSkeleton';
import { TaskLesson } from '../components/TaskLesson';
import { TaskProgressSummary } from '../components/TaskProgressSummary';
import { useTaskOverview } from '../hooks/useTaskOverview';
import { parseId } from '../utils/parseId';
import { LISTING_ROUTE } from '../utils/paths';
import {
  StyledBackLink,
  StyledStateBlock,
  StyledStateText,
  StyledTaskPage,
} from './TaskOverviewPage.styles';

const NotFound = () => (
  <StyledStateBlock>
    <StyledStateText role="alert">We couldn&apos;t find that task.</StyledStateText>
    <StyledBackLink to={LISTING_ROUTE}>← Back to Learning Paths</StyledBackLink>
  </StyledStateBlock>
);

/** `/learning-path/user/:userPathId/task/:taskId`. Lesson page; completion happens through the quiz. */
export function TaskOverviewPage() {
  const params = useParams();
  const pathId = parseId(params.userPathId);
  const taskId = parseId(params.taskId);
  const query = useTaskOverview(pathId, taskId);
  const [quizOpen, setQuizOpen] = useState(false);

  if (pathId === null || taskId === null) {
    return <NotFound />;
  }
  if (query.isPending) {
    return <SkillGridSkeleton />;
  }
  if (query.isError) {
    if (query.error instanceof ApiError && query.error.status === 404) {
      return <NotFound />;
    }
    return <QueryError message={query.error.message} onRetry={() => void query.refetch()} />;
  }

  const data = query.data;

  return (
    <StyledTaskPage>
      <StyledBackLink to={LISTING_ROUTE}>← Back to Learning Paths</StyledBackLink>
      <TaskProgressSummary pathName={data.path.name} progress={data.progress} />
      <TaskLesson
        task={data.task}
        userPathId={pathId}
        nextTaskId={data.next_task_id}
        onSubmitTask={() => setQuizOpen(true)}
      />
      <QuizModal
        open={quizOpen}
        onClose={() => setQuizOpen(false)}
        pathId={pathId}
        taskId={taskId}
        nextTaskId={data.next_task_id}
        completed={data.task.completed}
      />
    </StyledTaskPage>
  );
}
