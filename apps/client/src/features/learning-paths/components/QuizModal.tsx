import { useCallback, useState } from 'react';
import { Modal } from '@/components/Modal';
import { QuizPanel } from './QuizPanel';
import { StyledQuizModalBody } from './QuizModal.styles';

export interface QuizModalProps {
  open: boolean;
  onClose: () => void;
  pathId: number;
  taskId: number;
  nextTaskId: number | null;
  completed: boolean;
  onSolved?: () => void;
}

/** Quiz dialog. Close, backdrop and Escape are blocked while a submission is pending. */
export const QuizModal = ({
  open,
  onClose,
  pathId,
  taskId,
  nextTaskId,
  completed,
  onSolved,
}: QuizModalProps) => {
  const [pending, setPending] = useState(false);
  const handleClose = useCallback(() => {
    if (!pending) onClose();
  }, [pending, onClose]);

  return (
    <Modal
      open={open}
      title="Check your answer"
      onClose={handleClose}
      dismissOnBackdrop={!pending}
      dismissOnEscape={!pending}
      footer={
        <button type="button" onClick={handleClose} disabled={pending}>
          Close
        </button>
      }
    >
      <StyledQuizModalBody>
        <QuizPanel
          pathId={pathId}
          taskId={taskId}
          nextTaskId={nextTaskId}
          completed={completed}
          onSolved={onSolved}
          onPendingChange={setPending}
        />
      </StyledQuizModalBody>
    </Modal>
  );
};
