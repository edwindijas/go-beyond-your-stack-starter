import { useId } from 'react';
import { usePathAssistant } from '../../hooks/usePathAssistant';
import { isBusy } from '../../utils/assistantReducer';
import { MessageInput } from './MessageInput';
import { MessageList } from './MessageList';
import {
  StyledCollapse,
  StyledHeading,
  StyledPanel,
  StyledPanelHeader,
  StyledPanelNote,
  StyledPanelTitle,
  StyledSuggestion,
  StyledSuggestions,
} from './PathAssistant.styles';

export const SUGGESTED_QUESTIONS = [
  'Which of my existing skills are transferable?',
  'What is the biggest knowledge gap?',
  'What should I learn first?',
  'How long will this learning path take?',
] as const;

export interface PathAssistantProps {
  /** The target skill (`skills.id`) of the learning path. */
  skillId: number;
  /** Collapses the panel. The conversation is kept while the page stays open. */
  onCollapse: () => void;
}

/**
 * The AI assistant of a learning path. It summarises the learner's skill
 * analysis on first load, then answers questions. The server builds all
 * context itself, so the learner's skills and numbers cannot be forged here.
 */
export const PathAssistant = ({ skillId, onCollapse }: PathAssistantProps) => {
  const titleId = useId();
  const { messages, status, error, send, retry } = usePathAssistant(skillId);
  const showSuggestions = status === 'ready' && messages.length <= 1;
  return (
    <StyledPanel aria-labelledby={titleId}>
      <StyledPanelHeader>
        <StyledHeading>
          <StyledPanelTitle id={titleId}>AI Learning Assistant</StyledPanelTitle>
          <StyledPanelNote>
            Knows your skill analysis for this path. This chat is not saved.
          </StyledPanelNote>
        </StyledHeading>
        <StyledCollapse type="button" onClick={onCollapse}>
          Collapse
        </StyledCollapse>
      </StyledPanelHeader>
      <MessageList messages={messages} waiting={isBusy(status)} error={error} onRetry={retry} />
      {showSuggestions && (
        <StyledSuggestions aria-label="Suggested questions">
          {SUGGESTED_QUESTIONS.map((question) => (
            <li key={question}>
              <StyledSuggestion type="button" onClick={() => send(question)}>
                {question}
              </StyledSuggestion>
            </li>
          ))}
        </StyledSuggestions>
      )}
      <MessageInput
        disabled={status !== 'ready'}
        onSend={(text) => send(text)}
        placeholder="Ask about this learning path…"
        showCodeToggle={false}
      />
    </StyledPanel>
  );
};
