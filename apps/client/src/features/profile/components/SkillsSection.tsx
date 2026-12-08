import { Button } from '@/components/Button';
import { PlusIcon } from '@/layout/icons';
import type { UserSkillEntry } from '../schemas/profileSchemas';
import { SkillCard } from './SkillCard';
import {
  StyledEmptyState,
  StyledSkillGrid,
  StyledSkillsDescription,
  StyledSkillsHeader,
  StyledSkillsHeading,
  StyledSkillsSection,
  StyledSkillsTitle,
} from './SkillsSection.styles';

export interface SkillsSectionProps {
  skills: readonly UserSkillEntry[];
  onAdd: () => void;
  onEdit: (skill: UserSkillEntry) => void;
}

export const SkillsSection = ({ skills, onAdd, onEdit }: SkillsSectionProps) => (
  <StyledSkillsSection id="skills" aria-labelledby="skills-heading">
    <StyledSkillsHeader>
      <StyledSkillsHeading>
        <StyledSkillsTitle id="skills-heading">My Skills</StyledSkillsTitle>
        <StyledSkillsDescription>
          Manage the technologies, programming languages, and skills associated with your profile.
        </StyledSkillsDescription>
      </StyledSkillsHeading>
      <Button variant="primary" onClick={onAdd}>
        <PlusIcon />
        Add Skill
      </Button>
    </StyledSkillsHeader>
    {skills.length === 0 ? (
      <StyledEmptyState>
        You have not added any skills yet. Choose Add Skill to search or browse the catalogue.
      </StyledEmptyState>
    ) : (
      <StyledSkillGrid>
        {skills.map((skill) => (
          <SkillCard key={skill.id} skill={skill} onEdit={onEdit} />
        ))}
      </StyledSkillGrid>
    )}
  </StyledSkillsSection>
);
