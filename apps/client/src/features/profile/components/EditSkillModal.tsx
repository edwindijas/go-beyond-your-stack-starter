import { useId, useState } from 'react';
import type { FormEvent } from 'react';

import { Modal } from '@/components/Modal';
import { useRemoveSkill } from '../hooks/useRemoveSkill';
import { useUpdateSkill } from '../hooks/useUpdateSkill';
import type { UserSkillEntry } from '../schemas/profileSchemas';
import { skillLevels } from '../skillLevels';
import type { SkillLevel } from '../skillLevels';
import {
  StyledButton,
  StyledDangerButton,
  StyledError,
  StyledField,
  StyledFieldset,
  StyledForm,
  StyledLabel,
  StyledLegend,
  StyledNotice,
  StyledPrimaryButton,
  StyledRadioLabel,
  StyledSkillName,
} from './EditSkillModal.styles';

export const LOCKED_SKILL_MESSAGE =
  'This skill level is locked because it was determined by an assessment. Retake the assessment to update it.';

export interface EditSkillModalProps {
  open: boolean;
  skill: UserSkillEntry;
  onClose: () => void;
  /** Called with a message to announce after a successful save or removal. */
  onSuccess: (message: string) => void;
}

/** Mounts its content only while open, so all state resets on every open. */
export const EditSkillModal = ({ open, ...rest }: EditSkillModalProps) => {
  if (!open) return null;
  return <EditSkillModalContent {...rest} />;
};

type ContentProps = Omit<EditSkillModalProps, 'open'>;

const EditSkillModalContent = ({ skill, onClose, onSuccess }: ContentProps) => {
  const formId = useId();
  const [level, setLevel] = useState<SkillLevel>(skill.skill_level);
  const [confirming, setConfirming] = useState(false);
  const update = useUpdateSkill();
  const remove = useRemoveSkill();

  const pending = update.isPending || remove.isPending;
  const canSave = !skill.locked && level !== skill.skill_level && !pending;
  const error = update.isError ? update.error : remove.isError ? remove.error : null;

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault();
    if (!canSave) return;
    update.mutate(
      { id: skill.id, input: { skill_level: level } },
      {
        onSuccess: () => {
          onClose();
          onSuccess(`${skill.skill.name} level updated.`);
        },
      },
    );
  };

  const handleRemove = () => {
    remove.mutate(skill.id, {
      onSuccess: () => {
        onClose();
        onSuccess(`${skill.skill.name} removed from your profile.`);
      },
    });
  };

  const startConfirm = () => {
    update.reset();
    remove.reset();
    setConfirming(true);
  };

  const footer = skill.locked ? (
    <StyledButton type="button" onClick={onClose}>
      Close
    </StyledButton>
  ) : confirming ? (
    <>
      <StyledButton type="button" onClick={() => setConfirming(false)} disabled={pending}>
        Keep skill
      </StyledButton>
      <StyledDangerButton type="button" onClick={handleRemove} disabled={pending}>
        {remove.isPending ? 'Removing…' : 'Confirm remove'}
      </StyledDangerButton>
    </>
  ) : (
    <>
      <StyledDangerButton type="button" onClick={startConfirm} disabled={pending}>
        Remove skill
      </StyledDangerButton>
      <StyledButton type="button" onClick={onClose}>
        Cancel
      </StyledButton>
      <StyledPrimaryButton type="submit" form={formId} disabled={!canSave}>
        {update.isPending ? 'Saving…' : 'Save'}
      </StyledPrimaryButton>
    </>
  );

  return (
    <Modal open title="Edit skill" onClose={onClose} footer={footer}>
      <StyledForm id={formId} onSubmit={handleSubmit}>
        <StyledField>
          <StyledLabel>Skill</StyledLabel>
          <StyledSkillName>{skill.skill.name}</StyledSkillName>
        </StyledField>
        <StyledFieldset disabled={skill.locked || confirming || pending}>
          <StyledLegend>Level</StyledLegend>
          {skillLevels.map((option) => (
            <StyledRadioLabel key={option.value}>
              <input
                type="radio"
                name={`${formId}-level`}
                value={option.value}
                checked={level === option.value}
                onChange={() => setLevel(option.value)}
              />
              {option.label}
            </StyledRadioLabel>
          ))}
        </StyledFieldset>
        {skill.locked ? <StyledNotice>{LOCKED_SKILL_MESSAGE}</StyledNotice> : null}
        {confirming ? (
          <StyledNotice role="status">
            Remove {skill.skill.name} from your profile? This cannot be undone.
          </StyledNotice>
        ) : null}
        {error ? <StyledError role="alert">{error.message}</StyledError> : null}
      </StyledForm>
    </Modal>
  );
};
