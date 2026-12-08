import type { AssistantRole } from '../../schemas/assistantSchemas';
import { parseMessageBlocks } from '../../utils/messageBlocks';
import {
  StyledAuthor,
  StyledCodeBlock,
  StyledMessage,
  StyledParagraph,
} from './MessageItem.styles';

export interface MessageItemProps {
  role: AssistantRole;
  content: string;
}

/** One chat bubble. Replies may hold fenced code, which renders as a code block. Everything renders as text. */
export const MessageItem = ({ role, content }: MessageItemProps) => (
  <StyledMessage $role={role}>
    <StyledAuthor>{role === 'user' ? 'You' : 'Assistant'}</StyledAuthor>
    {parseMessageBlocks(content).map((block, index) =>
      block.type === 'code' ? (
        <StyledCodeBlock key={index} tabIndex={0}>
          <code data-language={block.language || undefined}>{block.text}</code>
        </StyledCodeBlock>
      ) : (
        <StyledParagraph key={index}>{block.text}</StyledParagraph>
      ),
    )}
  </StyledMessage>
);
