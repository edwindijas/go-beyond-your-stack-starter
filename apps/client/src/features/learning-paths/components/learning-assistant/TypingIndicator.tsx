import { StyledDot, StyledTypingIndicator } from './TypingIndicator.styles';

export interface TypingIndicatorProps {
  /** Spoken to screen readers. */
  label?: string;
}

/** Three animated dots that show the assistant is working. */
export const TypingIndicator = ({ label = 'The assistant is typing' }: TypingIndicatorProps) => (
  <StyledTypingIndicator role="status" aria-label={label}>
    {[0, 150, 300].map((delay) => (
      <StyledDot key={delay} $delay={delay} aria-hidden="true" />
    ))}
  </StyledTypingIndicator>
);
