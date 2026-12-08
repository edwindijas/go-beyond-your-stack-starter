import { useNavigate } from 'react-router';
import {
  StyledLockedButton,
  StyledLockedMessage,
  StyledLockedNotice,
  StyledLockedTitle,
} from './LockedNotice.styles';

export interface LockedNoticeProps {
  userPathId: number;
  currentTaskId: number;
  /** Name of the outstanding task. Falls back to a generic phrase when unknown. */
  currentTaskName?: string;
}

export const LockedNotice = ({ userPathId, currentTaskId, currentTaskName }: LockedNoticeProps) => {
  const navigate = useNavigate();
  const target = currentTaskName ? `"${currentTaskName}"` : 'your current task';
  return (
    <StyledLockedNotice aria-labelledby="locked-notice-title">
      <StyledLockedTitle id="locked-notice-title">This task is locked</StyledLockedTitle>
      <StyledLockedMessage>Complete {target} first. Tasks unlock in order.</StyledLockedMessage>
      <StyledLockedButton
        type="button"
        onClick={() => navigate(`/learning-path/user/${userPathId}/task/${currentTaskId}`)}
      >
        Go to Current Task
      </StyledLockedButton>
    </StyledLockedNotice>
  );
};
