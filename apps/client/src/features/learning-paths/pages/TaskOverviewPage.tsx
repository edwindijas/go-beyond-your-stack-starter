import { useNavigate, useParams } from 'react-router';
import { ApiError } from '@/features/auth';
import { CompletedTasks } from '../components/CompletedTasks';
import { CurrentTaskCard } from '../components/CurrentTaskCard';
import { LearningPathTimeline } from '../components/LearningPathTimeline';
import { QueryError } from '../components/QueryError';
import { SkillGridSkeleton } from '../components/SkillGridSkeleton';
import { TaskNavigation } from '../components/TaskNavigation';
import { TaskProgressSummary } from '../components/TaskProgressSummary';
import { UpcomingTasks } from '../components/UpcomingTasks';
import { useSetTaskCompleted } from '../hooks/useSetTaskCompleted';
import { useTaskOverview } from '../hooks/useTaskOverview';
import { parseId } from '../utils/parseId';
import { LISTING_ROUTE, taskRoute } from '../utils/paths';
import {
  StyledBackLink,
  StyledStateBlock,
  StyledStateText,
  StyledTaskPage,
  StyledToggleButton,
  StyledToggleRow,
} from './TaskOverviewPage.styles';

const NotFound = () => (
  <StyledStateBlock>
    <StyledStateText role="alert">We couldn&apos;t find that task.</StyledStateText>
    <StyledBackLink to={LISTING_ROUTE}>← Back to Learning Paths</StyledBackLink>
  </StyledStateBlock>
);

/** `/learning-path/user/:userPathId/task/:taskId`. */
export function TaskOverviewPage() {
  const params = useParams();
  const navigate = useNavigate();
  const pathId = parseId(params.userPathId);
  const taskId = parseId(params.taskId);
  const query = useTaskOverview(pathId, taskId);
  const setCompleted = useSetTaskCompleted();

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
  const { progress } = data;
  const isEmpty = progress.total_tasks === 0;
  const allDone = !isEmpty && progress.remaining_tasks === 0;
  const select = (id: number) => void navigate(taskRoute(pathId, id));

  return (
    <StyledTaskPage>
      <StyledBackLink to={LISTING_ROUTE}>← Back to Learning Paths</StyledBackLink>
      <TaskProgressSummary pathName={data.path.name} progress={progress} />
      {isEmpty ? (
        <StyledStateBlock>
          <StyledStateText>This path has no tasks yet.</StyledStateText>
        </StyledStateBlock>
      ) : (
        <>
          {allDone && (
            <StyledStateBlock role="status">
              <StyledStateText>You have completed every task in this path.</StyledStateText>
            </StyledStateBlock>
          )}
          {!allDone && data.current && (
            <CurrentTaskCard
              task={data.current}
              hasCompletedTasks={progress.completed_tasks > 0}
              onAction={select}
            />
          )}
          <TaskNavigation
            previousTaskId={data.previous_task_id}
            nextTaskId={data.next_task_id}
            currentLabel={data.task.concept.name}
            onNavigate={select}
          />
          <StyledToggleRow>
            <StyledToggleButton
              type="button"
              disabled={setCompleted.isPending}
              onClick={() =>
                setCompleted.mutate({ pathId, taskId, completed: !data.task.completed })
              }
            >
              {data.task.completed ? 'Mark as not completed' : 'Mark as completed'}
            </StyledToggleButton>
            {setCompleted.isError && (
              <StyledStateText role="alert">{setCompleted.error.message}</StyledStateText>
            )}
          </StyledToggleRow>
          <UpcomingTasks tasks={data.upcoming} onSelect={select} />
          <CompletedTasks tasks={data.completed} onSelect={select} />
          <LearningPathTimeline structure={data.structure} />
        </>
      )}
    </StyledTaskPage>
  );
}
