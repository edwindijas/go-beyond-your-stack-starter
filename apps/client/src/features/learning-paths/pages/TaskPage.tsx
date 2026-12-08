import { useQueryClient } from '@tanstack/react-query';
import { useCallback, useRef, useState } from 'react';
import { useParams } from 'react-router';
import { ApiError } from '@/features/auth';
import { HintsPanel } from '../components/HintsPanel';
import { LearningAssistant } from '../components/learning-assistant';
import { LessonHeader } from '../components/LessonHeader';
import { LockedNotice } from '../components/LockedNotice';
import { QueryError } from '../components/QueryError';
import { SkillGridSkeleton } from '../components/SkillGridSkeleton';
import { SolutionWorkspace } from '../components/solution';
import { TaskBrief } from '../components/TaskBrief';
import { TaskNavigator } from '../components/TaskNavigator';
import { learningPathsKeys } from '../hooks/learningPathsKeys';
import { useTaskWorkspaceOverview } from '../hooks/useTaskWorkspaceOverview';
import { lockErrorDataSchema } from '../schemas/taskSchemas';
import { parseId } from '../utils/parseId';
import { LISTING_ROUTE } from '../utils/paths';
import {
  StyledAssistantPane,
  StyledBackLink,
  StyledReadingColumn,
  StyledStateBlock,
  StyledStateText,
  StyledTaskLayout,
  StyledTaskPage,
  StyledViewTab,
  StyledViewTabs,
  type TaskView,
} from './TaskPage.styles';

const NotFound = () => (
  <StyledStateBlock>
    <StyledStateText role="alert">We couldn&apos;t find that task.</StyledStateText>
    <StyledBackLink to={LISTING_ROUTE}>← Back to Learning Paths</StyledBackLink>
  </StyledStateBlock>
);

/** Id of the task the learner must finish first, read from a 403 error body. */
const lockedTaskId = (error: Error): number | null => {
  if (!(error instanceof ApiError) || error.status !== 403) return null;
  const parsed = lockErrorDataSchema.safeParse(error.data);
  return parsed.success ? parsed.data.current_task_id : null;
};

/** `/learning-path/user/:userPathId/task/:taskId`. The learning workspace of one task. */
export function TaskPage() {
  const params = useParams();
  const queryClient = useQueryClient();
  const pathId = parseId(params.userPathId);
  const taskId = parseId(params.taskId);
  const query = useTaskWorkspaceOverview(pathId, taskId);
  const [view, setView] = useState<TaskView>('task');
  // The assistant reads the code when a message is sent, so typing does not re-render the page.
  const draftRef = useRef({ language: '', code: '' });
  const onDraftChange = useCallback((draft: { language: string; code: string }) => {
    draftRef.current = draft;
  }, []);
  const getDraft = useCallback(() => draftRef.current, []);

  if (pathId === null || taskId === null) {
    return <NotFound />;
  }
  if (query.isPending) {
    return <SkillGridSkeleton />;
  }
  if (query.isError) {
    const currentTaskId = lockedTaskId(query.error);
    if (currentTaskId !== null) {
      return <LockedNotice userPathId={pathId} currentTaskId={currentTaskId} />;
    }
    if (query.error instanceof ApiError && query.error.status === 404) {
      return <NotFound />;
    }
    return <QueryError message={query.error.message} onRetry={() => void query.refetch()} />;
  }

  const { task, path, previous, next, position } = query.data;
  const { concept, definition } = task;
  const onLocked = () => {
    void queryClient.invalidateQueries({
      queryKey: learningPathsKeys.taskWorkspaceOverview(pathId, taskId),
    });
  };

  return (
    <>
      <StyledViewTabs role="tablist" aria-label="Task view">
        <StyledViewTab
          type="button"
          role="tab"
          aria-selected={view === 'task'}
          onClick={() => setView('task')}
        >
          Task
        </StyledViewTab>
        <StyledViewTab
          type="button"
          role="tab"
          aria-selected={view === 'assistant'}
          onClick={() => setView('assistant')}
        >
          Assistant
        </StyledViewTab>
      </StyledViewTabs>
      <StyledTaskLayout>
        <StyledTaskPage $view={view}>
          <LessonHeader
            userPathId={pathId}
            pathName={path.name}
            conceptName={concept.name}
            conceptDescription={concept.description}
            level={concept.level}
            estimatedMinutes={definition?.estimated_minutes ?? null}
            completed={task.completed}
          />
          <StyledReadingColumn>
            <TaskBrief
              definition={definition}
              conceptName={concept.name}
              conceptDescription={concept.description}
            />
            {definition && <HintsPanel hints={definition.hints} />}
          </StyledReadingColumn>
          <SolutionWorkspace
            pathId={pathId}
            taskId={taskId}
            completed={task.completed}
            nextTaskId={next?.id ?? null}
            definition={definition}
            pathLanguage={path.language}
            onLocked={onLocked}
            onDraftChange={onDraftChange}
          />
          <TaskNavigator userPathId={pathId} previous={previous} next={next} position={position} />
        </StyledTaskPage>
        <StyledAssistantPane $view={view}>
          <LearningAssistant
            key={`${pathId}-${taskId}`}
            pathId={pathId}
            taskId={taskId}
            getDraft={getDraft}
          />
        </StyledAssistantPane>
      </StyledTaskLayout>
    </>
  );
}
