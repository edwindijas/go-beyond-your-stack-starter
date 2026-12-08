import { CodeEditor } from '@/components/CodeEditor';
import { ApiError } from '@/features/auth';
import { useSubmitCode } from '../../hooks/useSubmitCode';
import {
  StyledActions,
  StyledCodeSolution,
  StyledStatus,
  StyledSubmitButton,
  StyledSubmitError,
  StyledSuccess,
} from './CodeSolution.styles';
import type { WorkspaceProps } from './workspaceTypes';

/** Code editor with "Submit for Review". Submitting never completes the task. */
export const CodeSolution = ({
  pathId,
  taskId,
  completed,
  language,
  code,
  onCodeChange,
  loading,
  onLocked,
}: WorkspaceProps) => {
  const submit = useSubmitCode();
  const submitting = submit.isPending;
  const blank = code.trim() === '';

  const handleChange = (value: string) => {
    if (submit.isSuccess || submit.isError) submit.reset();
    onCodeChange(value);
  };

  const handleSubmit = () => {
    submit.mutate(
      { pathId, taskId, language, code },
      {
        onError: (error) => {
          if (error instanceof ApiError && error.status === 403) onLocked?.();
        },
      },
    );
  };

  return (
    <StyledCodeSolution>
      <CodeEditor
        value={code}
        language={language}
        onChange={handleChange}
        disabled={submitting || completed || loading}
        label="Your solution"
        placeholder="Write your solution here"
      />
      {completed && <StyledStatus role="status">This task is completed.</StyledStatus>}
      <StyledActions>
        <StyledSubmitButton
          type="button"
          disabled={submitting || completed || loading || blank}
          onClick={handleSubmit}
        >
          Submit for Review
        </StyledSubmitButton>
        {submitting && <StyledStatus role="status">Submitting…</StyledStatus>}
        {submit.isSuccess && (
          <StyledSuccess role="status">Code received and waiting for review.</StyledSuccess>
        )}
      </StyledActions>
      {submit.isError && (
        <StyledSubmitError role="alert">
          {submit.error.message || 'Submission failed.'}
        </StyledSubmitError>
      )}
    </StyledCodeSolution>
  );
};
