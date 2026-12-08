import { useId } from 'react';
import { useLearningAssistant, type AssistantDraft } from '../../hooks/useLearningAssistant';
import { isBusy } from '../../utils/assistantReducer';
import { AssistantHeader } from './AssistantHeader';
import { StyledAssistant } from './LearningAssistant.styles';
import { MessageInput } from './MessageInput';
import { MessageList } from './MessageList';

export interface LearningAssistantProps {
  pathId: number;
  taskId: number;
  /** Returns the learner's current code and language. */
  getDraft?: () => AssistantDraft;
}

/**
 * The AI tutor panel of one task. It explains the task on first load, then
 * answers questions. Mount it with a `key` per task so each task gets its own conversation.
 */
export const LearningAssistant = ({ pathId, taskId, getDraft }: LearningAssistantProps) => {
  const titleId = useId();
  const { messages, status, error, send, retry } = useLearningAssistant({
    pathId,
    taskId,
    getDraft,
  });

  return (
    <StyledAssistant aria-labelledby={titleId}>
      <AssistantHeader titleId={titleId} />
      <MessageList messages={messages} waiting={isBusy(status)} error={error} onRetry={retry} />
      <MessageInput disabled={status !== 'ready'} onSend={send} />
    </StyledAssistant>
  );
};
