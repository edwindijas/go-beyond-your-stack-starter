import { QuizPanel } from '../QuizPanel';
import { StyledChoiceSolution, StyledChoiceTitle } from './ChoiceSolution.styles';
import type { WorkspaceProps } from './workspaceTypes';

/** Multiple-choice interface. Below a code editor it is titled "Check your understanding". */
export const ChoiceSolution = ({
  pathId,
  taskId,
  completed,
  nextTaskId,
  language,
  hasCodeInterface,
}: WorkspaceProps) => (
  <StyledChoiceSolution aria-label={hasCodeInterface ? undefined : 'Multiple choice'}>
    {hasCodeInterface && <StyledChoiceTitle>Check your understanding</StyledChoiceTitle>}
    <QuizPanel
      key={language}
      pathId={pathId}
      taskId={taskId}
      nextTaskId={nextTaskId}
      completed={completed}
      language={language || undefined}
    />
  </StyledChoiceSolution>
);
