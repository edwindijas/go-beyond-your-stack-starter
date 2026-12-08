import type { ReactNode } from 'react';

/** Props every solution interface receives from `SolutionWorkspace`. */
export interface WorkspaceProps {
  pathId: number;
  taskId: number;
  /** True when the task is already completed. */
  completed: boolean;
  /** Next open task of the path, or null when there is none. */
  nextTaskId: number | null;
  /** Selected language. */
  language: string;
  /** Source code draft of the selected language. */
  code: string;
  onCodeChange: (code: string) => void;
  /** True when a code interface is shown, so the choice interface is a secondary section. */
  hasCodeInterface: boolean;
  /** True while the latest submission is still loading. */
  loading: boolean;
  /** True when the task has a submission that is not reviewed yet. */
  hasPendingSubmission: boolean;
  /** Called when a submission is refused because the task is locked. */
  onLocked?: () => void;
}

export type WorkspaceEntry = (props: WorkspaceProps) => ReactNode;
