import type { UserSkillEntry } from '../schemas/profileSchemas';
import { SkillRow } from './SkillRow';
import {
  StyledAddButton,
  StyledEmptyState,
  StyledSkillList,
  StyledSkillsHeader,
  StyledSkillsSection,
  StyledSkillsTitle,
} from './SkillsSection.styles';

export interface SkillsSectionProps {
  skills: readonly UserSkillEntry[];
  onAdd: () => void;
  onEdit: (skill: UserSkillEntry) => void;
}

export const SkillsSection = ({ skills, onAdd, onEdit }: SkillsSectionProps) => (
  <StyledSkillsSection aria-labelledby="skills-heading">
    <StyledSkillsHeader>
      <StyledSkillsTitle id="skills-heading">Skills</StyledSkillsTitle>
      <StyledAddButton type="button" onClick={onAdd}>
        Add Skill
      </StyledAddButton>
    </StyledSkillsHeader>
    {skills.length === 0 ? (
      <StyledEmptyState>
        You have not added any skills yet. Choose Add Skill to pick a skill and set your level.
      </StyledEmptyState>
    ) : (
      <StyledSkillList>
        {skills.map((skill) => (
          <SkillRow key={skill.id} skill={skill} onEdit={onEdit} />
        ))}
      </StyledSkillList>
    )}
  </StyledSkillsSection>
);
