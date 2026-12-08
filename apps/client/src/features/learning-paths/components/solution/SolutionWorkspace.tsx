import { useEffect } from 'react';
import { useDrafts } from '../../hooks/useDrafts';
import { useLatestSubmission } from '../../hooks/useLatestSubmission';
import type { TaskDefinition } from '../../schemas/taskSchemas';
import { lockedLanguage } from '../../utils/drafts';
import { LanguageSelector } from '../LanguageSelector';
import { VerificationPanel } from '../VerificationPanel';
import { StyledEmpty, StyledWorkspace, StyledWorkspaceTitle } from './SolutionWorkspace.styles';
import { interfacesFor, workspaceRegistry } from './workspaceRegistry';

export interface SolutionWorkspaceProps {
  pathId: number;
  taskId: number;
  completed: boolean;
  nextTaskId: number | null;
  /** The task definition. When null the workspace renders nothing. */
  definition: TaskDefinition | null;
  /** Language of the path. The workspace is locked to it when the task offers it. */
  pathLanguage: string;
  /** Called when a submission is refused because the task is locked. */
  onLocked?: () => void;
  /** Called with the selected language and code whenever either changes. */
  onDraftChange?: (draft: { language: string; code: string }) => void;
}

/** "Your Solution": renders nothing when the task has no definition. */
export const SolutionWorkspace = ({ definition, ...rest }: SolutionWorkspaceProps) =>
  definition ? <WorkspaceContent definition={definition} {...rest} /> : null;

type WorkspaceContentProps = Omit<SolutionWorkspaceProps, 'definition'> & {
  definition: TaskDefinition;
};

/** Picks the interfaces for the task type and owns the per-language drafts. */
const WorkspaceContent = ({
  pathId,
  taskId,
  completed,
  nextTaskId,
  definition,
  pathLanguage,
  onLocked,
  onDraftChange,
}: WorkspaceContentProps) => {
  const language = lockedLanguage(
    definition.languages,
    pathLanguage,
    definition.reference_language,
  );
  const drafts = useDrafts([language], language);
  const { language: draftLanguage, code: draftCode } = drafts;
  useEffect(() => {
    onDraftChange?.({ language: draftLanguage, code: draftCode });
  }, [onDraftChange, draftLanguage, draftCode]);
  const hasCodeInterface = definition.type in workspaceRegistry;
  const entries = interfacesFor(definition);
  const latest = useLatestSubmission(
    hasCodeInterface ? pathId : null,
    hasCodeInterface ? taskId : null,
  );
  const submission = latest.data ?? null;
  const { load } = drafts;

  useEffect(() => {
    if (submission && submission.language === language) {
      load(submission.language, submission.code);
    }
  }, [submission, language, load]);

  const props = {
    pathId,
    taskId,
    completed,
    nextTaskId,
    language: drafts.language,
    code: drafts.code,
    onCodeChange: drafts.edit,
    hasCodeInterface,
    loading: hasCodeInterface && latest.isPending,
    hasPendingSubmission: submission?.status === 'pending',
    onLocked,
  };

  return (
    <StyledWorkspace aria-labelledby={`solution-title-${taskId}`}>
      <StyledWorkspaceTitle id={`solution-title-${taskId}`}>Your Solution</StyledWorkspaceTitle>
      {entries.length === 0 ? (
        <StyledEmpty>This task has no solution interface yet.</StyledEmpty>
      ) : (
        <>
          <LanguageSelector
            languages={[language]}
            value={language}
            onChange={drafts.switchLanguage}
            disabled
          />
          {entries.map((Entry, index) => (
            <Entry key={index} {...props} />
          ))}
          {hasCodeInterface && (
            <VerificationPanel hasPendingSubmission={props.hasPendingSubmission} />
          )}
        </>
      )}
    </StyledWorkspace>
  );
};
