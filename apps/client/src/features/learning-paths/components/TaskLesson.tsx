import { taskRoute, userPathRoute } from '../utils/paths';
import type { TaskItem } from '../schemas/overviewSchemas';
import {
  StyledCompletedBadge,
  StyledLesson,
  StyledLessonHeader,
  StyledLessonLink,
  StyledLessonMeta,
  StyledLessonText,
  StyledLessonTitle,
  StyledSubmitButton,
} from './TaskLesson.styles';
import { taskDifficulty } from './taskLabels';

export interface TaskLessonProps {
  task: TaskItem;
  /** `user_path.id` of the path that holds the task. */
  userPathId: number;
  /** Id of the next task, or null when the task is the last one. */
  nextTaskId: number | null;
  onSubmitTask?: () => void;
}

export const TaskLesson = ({ task, userPathId, nextTaskId, onSubmitTask }: TaskLessonProps) => (
  <StyledLesson aria-label="Lesson">
    <StyledLessonHeader>
      <StyledLessonTitle>{task.concept.name}</StyledLessonTitle>
      {task.completed && <StyledCompletedBadge>Completed</StyledCompletedBadge>}
    </StyledLessonHeader>
    <StyledLessonText>{task.concept.description}</StyledLessonText>
    <StyledLessonMeta>
      <div>
        <dt>Level</dt>
        <dd>{task.concept.level}</dd>
      </div>
      <div>
        <dt>Difficulty</dt>
        <dd>{taskDifficulty(task)}</dd>
      </div>
      {task.task && (
        <div>
          <dt>Estimated time</dt>
          <dd>{task.task.estimated_minutes} min</dd>
        </div>
      )}
    </StyledLessonMeta>
    {task.task && (
      <>
        <StyledLessonTitle as="h3">{task.task.title}</StyledLessonTitle>
        <StyledLessonText>Expected outcome: {task.task.expected_outcome}</StyledLessonText>
      </>
    )}
    <StyledSubmitButton type="button" onClick={() => onSubmitTask?.()}>
      Submit Task
    </StyledSubmitButton>
    {task.completed &&
      (nextTaskId !== null ? (
        <StyledLessonLink to={taskRoute(userPathId, nextTaskId)}>Next task</StyledLessonLink>
      ) : (
        <StyledLessonLink to={userPathRoute(userPathId)}>Back to path</StyledLessonLink>
      ))}
  </StyledLesson>
);
