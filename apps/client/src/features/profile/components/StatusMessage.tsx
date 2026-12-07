import { StyledStatusMessage } from './StatusMessage.styles';

export interface StatusMessageProps {
  variant: 'success' | 'error';
  message: string;
}

/** Announces a success (`role="status"`) or error (`role="alert"`) message. */
export const StatusMessage = ({ variant, message }: StatusMessageProps) => (
  <StyledStatusMessage $variant={variant} role={variant === 'error' ? 'alert' : 'status'}>
    {message}
  </StyledStatusMessage>
);
