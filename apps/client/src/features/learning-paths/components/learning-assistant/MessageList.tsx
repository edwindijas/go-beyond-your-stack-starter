import { useEffect, useRef } from 'react';
import type { ChatMessage } from '../../utils/assistantHistory';
import { MessageItem } from './MessageItem';
import {
  StyledErrorBox,
  StyledErrorText,
  StyledMessageList,
  StyledRetryButton,
  StyledTypingItem,
} from './MessageList.styles';
import { TypingIndicator } from './TypingIndicator';

export interface MessageListProps {
  messages: readonly ChatMessage[];
  /** Shows the typing indicator. */
  waiting: boolean;
  /** Message of the failed request, or null. */
  error: string | null;
  onRetry: () => void;
}

/** The conversation. It is a live log, so screen readers announce new replies. */
export const MessageList = ({ messages, waiting, error, onRetry }: MessageListProps) => {
  const listRef = useRef<HTMLOListElement>(null);

  useEffect(() => {
    const list = listRef.current;
    if (list) list.scrollTop = list.scrollHeight;
  }, [messages.length, waiting, error]);

  return (
    <StyledMessageList ref={listRef} role="log" aria-live="polite" aria-label="Conversation">
      {messages.map((message) => (
        <MessageItem key={message.id} role={message.role} content={message.content} />
      ))}
      {waiting && (
        <StyledTypingItem>
          <TypingIndicator />
        </StyledTypingItem>
      )}
      {error && (
        <StyledErrorBox role="alert">
          <StyledErrorText>{error}</StyledErrorText>
          <StyledRetryButton type="button" onClick={onRetry}>
            Try again
          </StyledRetryButton>
        </StyledErrorBox>
      )}
    </StyledMessageList>
  );
};
