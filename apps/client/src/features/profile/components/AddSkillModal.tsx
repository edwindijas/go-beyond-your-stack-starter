import { useId, useState } from 'react';
import type { FormEvent } from 'react';
import { Modal } from '@/components/Modal';
import { useAddSkill } from '../hooks/useAddSkill';
import { useAvailableSkills } from '../hooks/useAvailableSkills';
import { skillLevels } from '../skillLevels';
import type { SkillLevel } from '../skillLevels';
import {
  StyledButton,
  StyledError,
  StyledField,
  StyledFieldset,
  StyledForm,
  StyledLabel,
  StyledLegend,
  StyledMessage,
  StyledPrimaryButton,
  StyledRadioLabel,
  StyledSelect,
} from './AddSkillModal.styles';

export interface AddSkillModalProps {
  open: boolean;
  onClose: () => void;
  onSuccess: (message: string) => void;
}

const FORM_ID_PREFIX = 'add-skill-form';

/** Mounts its content only while open, so all state resets on every open. */
export const AddSkillModal = ({ open, onClose, onSuccess }: AddSkillModalProps) => {
  if (!open) return null;
  return <AddSkillModalContent onClose={onClose} onSuccess={onSuccess} />;
};

type ContentProps = Omit<AddSkillModalProps, 'open'>;

const AddSkillModalContent = ({ onClose, onSuccess }: ContentProps) => {
  const formId = `${FORM_ID_PREFIX}-${useId()}`;
  const [skillId, setSkillId] = useState('');
  const [level, setLevel] = useState<SkillLevel>('basic');
  const available = useAvailableSkills();
  const add = useAddSkill();

  const skills = available.data ?? [];
  const isEmpty = available.isSuccess && skills.length === 0;
  const canSave = skillId !== '' && !add.isPending && available.isSuccess;

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault();
    if (!canSave) return;
    const selected = skills.find((s) => String(s.id) === skillId);
    add.mutate(
      { skill_id: Number(skillId), skill_level: level },
      {
        onSuccess: () => {
          onClose();
          onSuccess(`${selected?.name ?? 'Skill'} added to your profile.`);
        },
      },
    );
  };

  return (
    <Modal
      open
      title="Add skill"
      onClose={onClose}
      footer={
        <>
          <StyledButton type="button" onClick={onClose}>
            Cancel
          </StyledButton>
          <StyledPrimaryButton type="submit" form={formId} disabled={!canSave}>
            {add.isPending ? 'Saving…' : 'Save'}
          </StyledPrimaryButton>
        </>
      }
    >
      <StyledForm id={formId} onSubmit={handleSubmit}>
        {available.isPending ? <StyledMessage role="status">Loading skills…</StyledMessage> : null}
        {available.isError ? (
          <StyledField>
            <StyledError role="alert">
              {available.error.message || 'Could not load skills.'}
            </StyledError>
            <div>
              <StyledButton type="button" onClick={() => void available.refetch()}>
                Retry
              </StyledButton>
            </div>
          </StyledField>
        ) : null}
        {isEmpty ? <StyledMessage>There are no more skills to add.</StyledMessage> : null}
        {available.isSuccess && !isEmpty ? (
          <StyledField>
            <StyledLabel htmlFor={`${formId}-skill`}>Skill</StyledLabel>
            <StyledSelect
              id={`${formId}-skill`}
              value={skillId}
              onChange={(e) => setSkillId(e.target.value)}
            >
              <option value="">Select a skill</option>
              {skills.map((s) => (
                <option key={s.id} value={String(s.id)}>
                  {s.name}
                </option>
              ))}
            </StyledSelect>
          </StyledField>
        ) : null}
        <StyledFieldset>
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
        {add.isError ? <StyledError role="alert">{add.error.message}</StyledError> : null}
      </StyledForm>
    </Modal>
  );
};
