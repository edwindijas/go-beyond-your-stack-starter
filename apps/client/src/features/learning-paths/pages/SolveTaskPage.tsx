import { useParams } from 'react-router';
import { ApiError } from '@/features/auth';
import { QueryError } from '../components/QueryError';
import { QuizPanel } from '../components/QuizPanel';
import { SkillGridSkeleton } from '../components/SkillGridSkeleton';
import { useTaskOverview } from '../hooks/useTaskOverview';
import { parseId } from '../utils/parseId';
import { LISTING_ROUTE, taskRoute } from '../utils/paths';
import {
  StyledBackLink,
  StyledConcept,
  StyledHints,
  StyledSection,
  StyledSectionTitle,
  StyledSolveHeader,
  StyledSolvePage,
  StyledSolveTitle,
  StyledStateBlock,
  StyledStateText,
  StyledText,
} from './SolveTaskPage.styles';

const NotFound = () => (
  <StyledStateBlock>
    <StyledStateText role="alert">We couldn&apos;t find that task.</StyledStateText>
    <StyledBackLink to={LISTING_ROUTE}>← Back to Learning Paths</StyledBackLink>
  </StyledStateBlock>
);

/** `/learning-path/user/:userPathId/task/:taskId/solve`. Full-page quiz for one task. */
export function SolveTaskPage() {
  const params = useParams();
  const pathId = parseId(params.userPathId);
  const taskId = parseId(params.taskId);
  const query = useTaskOverview(pathId, taskId);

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

  const { task, detail } = query.data;
  const title = task.task?.title ?? task.concept.name;
  const description = detail?.description ?? task.concept.description;
  const hints = detail?.hints ?? [];

  return (
    <StyledSolvePage>
      <StyledBackLink to={taskRoute(pathId, taskId)}>← Back to lesson</StyledBackLink>
      <StyledSolveHeader>
        <StyledSolveTitle>{title}</StyledSolveTitle>
        <StyledConcept>Concept: {task.concept.name}</StyledConcept>
      </StyledSolveHeader>
      <StyledSection aria-label="Task description">
        <StyledSectionTitle>Task</StyledSectionTitle>
        <StyledText>{description}</StyledText>
        {task.task && <StyledText>Expected outcome: {task.task.expected_outcome}</StyledText>}
      </StyledSection>
      {hints.length > 0 && (
        <StyledSection aria-label="Hints">
          <StyledSectionTitle>Hints</StyledSectionTitle>
          <StyledHints>
            {hints.map((hint) => (
              <li key={hint}>{hint}</li>
            ))}
          </StyledHints>
        </StyledSection>
      )}
      <QuizPanel
        pathId={pathId}
        taskId={taskId}
        nextTaskId={query.data.next_task_id}
        completed={task.completed}
      />
    </StyledSolvePage>
  );
}
