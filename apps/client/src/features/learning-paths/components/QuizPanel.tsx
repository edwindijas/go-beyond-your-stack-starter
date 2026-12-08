import { useEffect, useRef, useState } from 'react';
import { useQuestion } from '../hooks/useQuestion';
import { useSubmitAnswer } from '../hooks/useSubmitAnswer';
import { taskRoute, userPathRoute } from '../utils/paths';
import { QueryError } from './QueryError';
import {
  StyledActions,
  StyledButton,
  StyledCode,
  StyledError,
  StyledExplanation,
  StyledFeedback,
  StyledLoading,
  StyledNextLink,
  StyledOption,
  StyledOptions,
  StyledPanel,
  StyledQuestion,
  StyledSecondaryButton,
  StyledVerdict,
} from './QuizPanel.styles';

export type QuizPhase = 'loading' | 'error' | 'answering' | 'submitting' | 'incorrect' | 'correct';

export interface QuizPanelProps {
  pathId: number;
  taskId: number;
  /** Next open task of the path, or null when there is none. */
  nextTaskId: number | null;
  /** True when the task is already completed. */
  completed: boolean;
  /** Called once after the server accepts a correct answer. */
  onSolved?: () => void;
  /** Called whenever a submission starts or finishes. */
  onPendingChange?: (pending: boolean) => void;
}

/** Multiple-choice panel shared by the quiz modal and the solve page. */
export const QuizPanel = ({
  pathId,
  taskId,
  nextTaskId,
  completed,
  onSolved,
  onPendingChange,
}: QuizPanelProps) => {
  const question = useQuestion(pathId, taskId);
  const submit = useSubmitAnswer();
  const [selected, setSelected] = useState<string | null>(null);
  const onSolvedRef = useRef(onSolved);
  useEffect(() => {
    onSolvedRef.current = onSolved;
  }, [onSolved]);

  const pending = submit.isPending;
  const onPendingChangeRef = useRef(onPendingChange);
  useEffect(() => {
    onPendingChangeRef.current = onPendingChange;
  }, [onPendingChange]);
  useEffect(() => {
    onPendingChangeRef.current?.(pending);
    return () => {
      if (pending) onPendingChangeRef.current?.(false);
    };
  }, [pending]);

  const verdict = submit.data;
  const solved = completed || verdict?.correct === true;

  let phase: QuizPhase;
  if (question.isPending) phase = 'loading';
  else if (question.isError) phase = 'error';
  else if (submit.isPending) phase = 'submitting';
  else if (solved) phase = 'correct';
  else if (verdict && !verdict.correct) phase = 'incorrect';
  else phase = 'answering';

  if (phase === 'loading') {
    return (
      <StyledPanel aria-busy="true">
        <StyledLoading role="status">Loading question…</StyledLoading>
      </StyledPanel>
    );
  }
  if (phase === 'error' || !question.data) {
    return (
      <StyledPanel>
        <QueryError message={question.error?.message} onRetry={() => void question.refetch()} />
      </StyledPanel>
    );
  }

  const { data } = question;
  const locked = phase === 'submitting' || phase === 'correct' || phase === 'incorrect';
  const nextId = verdict?.task ? verdict.task.next_task_id : nextTaskId;

  const handleSubmit = () => {
    if (selected === null) return;
    submit.mutate(
      { pathId, taskId, optionId: selected },
      {
        onSuccess: (result) => {
          if (result.correct) onSolvedRef.current?.();
        },
      },
    );
  };

  const handleRetry = () => {
    submit.reset();
    setSelected(null);
  };

  return (
    <StyledPanel>
      <StyledQuestion id={`quiz-question-${taskId}`}>{data.question}</StyledQuestion>
      <StyledOptions disabled={locked} aria-labelledby={`quiz-question-${taskId}`}>
        {data.options.map((option) => (
          <StyledOption key={option.id} $selected={selected === option.id} $disabled={locked}>
            <input
              type="radio"
              name={`quiz-${taskId}`}
              value={option.id}
              checked={selected === option.id}
              disabled={locked}
              onChange={() => setSelected(option.id)}
              aria-label={`Option ${option.id}`}
            />
            <StyledCode>{option.code}</StyledCode>
          </StyledOption>
        ))}
      </StyledOptions>

      {submit.isError && phase === 'answering' && (
        <StyledError role="alert">{submit.error.message || 'Submission failed.'}</StyledError>
      )}
      {phase === 'submitting' && <StyledLoading role="status">Checking your answer…</StyledLoading>}

      {phase === 'incorrect' && verdict && (
        <StyledFeedback $correct={false}>
          <StyledVerdict $correct={false} role="status">
            Incorrect. Try again.
          </StyledVerdict>
          <StyledExplanation>{verdict.explanation}</StyledExplanation>
        </StyledFeedback>
      )}

      {phase === 'correct' && (
        <StyledFeedback $correct>
          <StyledVerdict $correct role="status">
            Correct! Task completed.
          </StyledVerdict>
          {verdict?.correct && <StyledExplanation>{verdict.explanation}</StyledExplanation>}
          <StyledNextLink to={nextId !== null ? taskRoute(pathId, nextId) : userPathRoute(pathId)}>
            {nextId !== null ? 'Next task' : 'Back to path'}
          </StyledNextLink>
        </StyledFeedback>
      )}

      <StyledActions>
        {phase === 'incorrect' ? (
          <StyledSecondaryButton type="button" onClick={handleRetry}>
            Try again
          </StyledSecondaryButton>
        ) : (
          <StyledButton type="button" disabled={selected === null || locked} onClick={handleSubmit}>
            Submit Answer
          </StyledButton>
        )}
      </StyledActions>
    </StyledPanel>
  );
};
