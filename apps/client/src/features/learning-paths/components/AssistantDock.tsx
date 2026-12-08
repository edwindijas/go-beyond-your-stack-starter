import { useState } from 'react';
import { PathAssistant } from './learning-assistant';
import { StyledBackdrop, StyledDock } from './AssistantDock.styles';

export interface AssistantDockProps {
  /** The target skill (`skills.id`) of the learning path. */
  skillId: number;
  open: boolean;
  onClose: () => void;
}

/**
 * The right-hand column that holds the assistant: a sticky sidebar on wide
 * screens and a drawer on narrow ones. The assistant mounts on the first open
 * and stays mounted while collapsed, so the conversation survives collapsing.
 */
export const AssistantDock = ({ skillId, open, onClose }: AssistantDockProps) => {
  const [wasOpen, setWasOpen] = useState(open);
  if (open && !wasOpen) setWasOpen(true);
  return (
    <>
      {open && <StyledBackdrop data-testid="assistant-backdrop" onClick={onClose} />}
      <StyledDock $open={open} aria-label="AI learning assistant">
        {wasOpen && <PathAssistant skillId={skillId} onCollapse={onClose} />}
      </StyledDock>
    </>
  );
};
