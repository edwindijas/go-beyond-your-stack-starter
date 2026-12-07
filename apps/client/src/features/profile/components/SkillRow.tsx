import type { UserSkillEntry } from '../schemas/profileSchemas';
import { skillLevels } from '../skillLevels';
import {
  StyledLockedBadge,
  StyledRowButton,
  StyledSkillLevel,
  StyledSkillName,
  StyledSkillRow,
} from './SkillRow.styles';

export interface SkillRowProps {
  skill: UserSkillEntry;
  onEdit: (skill: UserSkillEntry) => void;
}

export const SkillRow = ({ skill, onEdit }: SkillRowProps) => {
  const label =
    skillLevels.find((level) => level.value === skill.skill_level)?.label ?? skill.skill_level;

  return (
    <StyledSkillRow>
      <StyledSkillName>{skill.skill.name}</StyledSkillName>
      <StyledSkillLevel>{label}</StyledSkillLevel>
      {skill.locked ? <StyledLockedBadge>Locked</StyledLockedBadge> : null}
      <StyledRowButton
        type="button"
        aria-label={`Edit ${skill.skill.name}`}
        onClick={() => onEdit(skill)}
      >
        Edit
      </StyledRowButton>
    </StyledSkillRow>
  );
};
