import { useId } from 'react';
import { useTargetSkills } from '../hooks/useTargetSkills';
import { StyledField, StyledHint, StyledLabel, StyledSelect } from './TargetSkillSelect.styles';

interface TargetSkillSelectProps {
  value?: number;
  onChange: (skillId: number) => void;
}

export const TargetSkillSelect = ({ value, onChange }: TargetSkillSelectProps) => {
  const id = useId();
  const { data, isPending, isError } = useTargetSkills();

  return (
    <StyledField>
      <StyledLabel htmlFor={id}>Target skill</StyledLabel>
      <StyledSelect
        id={id}
        value={value === undefined ? '' : String(value)}
        disabled={isPending || isError}
        onChange={(event) => {
          const next = Number(event.target.value);
          if (Number.isInteger(next) && next > 0) onChange(next);
        }}
      >
        <option value="" disabled>
          {isPending ? 'Loading skills…' : 'Select a skill'}
        </option>
        {data?.map((skill) => (
          <option key={skill.id} value={skill.id}>
            {skill.name}
          </option>
        ))}
      </StyledSelect>
      {isError && <StyledHint role="alert">Could not load skills.</StyledHint>}
    </StyledField>
  );
};
