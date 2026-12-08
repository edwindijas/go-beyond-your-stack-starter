import { PencilIcon } from '@/layout/icons';
import type { UserSkillEntry } from '../schemas/profileSchemas';
import { categoryLabel } from '../skillCatalogue';
import { skillLevels } from '../skillLevels';
import {
  StyledEditButton,
  StyledSkillCard,
  StyledSkillMeta,
  StyledSkillName,
  StyledSkillText,
} from './SkillCard.styles';

export interface SkillCardProps {
  skill: UserSkillEntry;
  onEdit: (skill: UserSkillEntry) => void;
}

/** Compact card for one skill on the profile, with an action to edit or remove it. */
export const SkillCard = ({ skill, onEdit }: SkillCardProps) => {
  const level =
    skillLevels.find((option) => option.value === skill.skill_level)?.label ?? skill.skill_level;
  const meta = [categoryLabel(skill.skill.type), level, skill.locked ? 'Locked' : null]
    .filter(Boolean)
    .join(' · ');
  return (
    <StyledSkillCard>
      <StyledSkillText>
        <StyledSkillName title={skill.skill.name}>{skill.skill.name}</StyledSkillName>
        <StyledSkillMeta>{meta}</StyledSkillMeta>
      </StyledSkillText>
      <StyledEditButton
        type="button"
        aria-label={`Edit ${skill.skill.name}`}
        title="Edit or remove"
        onClick={() => onEdit(skill)}
      >
        <PencilIcon />
      </StyledEditButton>
    </StyledSkillCard>
  );
};
