import { useState, type FormEvent, type KeyboardEvent } from 'react';
import { ASSISTANT_LIMITS } from '../../schemas/assistantSchemas';
import {
  StyledCodeToggle,
  StyledForm,
  StyledRow,
  StyledSendButton,
  StyledTextarea,
} from './MessageInput.styles';

export interface MessageInputProps {
  /** True while a request runs or after it failed. The learner cannot send then. */
  disabled: boolean;
  /** Called with the text and whether to attach the current code. */
  onSend: (text: string, includeCode: boolean) => void;
  /** Placeholder of the box. */
  placeholder?: string;
  /** Shows the "Include my current code" option. On by default. */
  showCodeToggle?: boolean;
}

/**
 * The message box, pinned under the conversation. Enter sends and Shift+Enter
 * adds a line. The box empties only when the text is sent.
 */
export const MessageInput = ({
  disabled,
  onSend,
  placeholder = 'Ask about the task…',
  showCodeToggle = true,
}: MessageInputProps) => {
  const [text, setText] = useState('');
  const [includeCode, setIncludeCode] = useState(true);
  const canSend = !disabled && text.trim() !== '';

  const submit = () => {
    if (!canSend) return;
    onSend(text, includeCode);
    setText('');
  };

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault();
    submit();
  };

  const handleKeyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
    if (event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
      event.preventDefault();
      submit();
    }
  };

  return (
    <StyledForm onSubmit={handleSubmit}>
      <StyledRow>
        <StyledTextarea
          aria-label="Message to the assistant"
          placeholder={placeholder}
          rows={2}
          maxLength={ASSISTANT_LIMITS.maxMessageChars}
          value={text}
          disabled={disabled}
          onChange={(event) => setText(event.target.value)}
          onKeyDown={handleKeyDown}
        />
        <StyledSendButton type="submit" disabled={!canSend}>
          Send
        </StyledSendButton>
      </StyledRow>
      {showCodeToggle && (
        <StyledCodeToggle>
          <input
            type="checkbox"
            checked={includeCode}
            onChange={(event) => setIncludeCode(event.target.checked)}
          />
          Include my current code
        </StyledCodeToggle>
      )}
    </StyledForm>
  );
};
