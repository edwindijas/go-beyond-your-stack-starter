import type { TaskDefinition } from '../../schemas/taskSchemas';
import { ChoiceSolution } from './ChoiceSolution';
import { CodeSolution } from './CodeSolution';
import type { WorkspaceEntry } from './workspaceTypes';

/** One entry per task type. A new type adds one entry here. */
export const workspaceRegistry: Record<string, WorkspaceEntry> = {
  'code-writing': CodeSolution,
};

/** Interfaces for a task, in display order. ChoiceSolution is added for any type with a choice question. */
export const interfacesFor = (
  definition: Pick<TaskDefinition, 'type' | 'has_choice_question'>,
): WorkspaceEntry[] => {
  const entries: WorkspaceEntry[] = [];
  const typed = workspaceRegistry[definition.type];
  if (typed) entries.push(typed);
  if (definition.has_choice_question) entries.push(ChoiceSolution);
  return entries;
};
