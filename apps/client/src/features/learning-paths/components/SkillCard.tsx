import { SkillIllustration } from './SkillIllustration';
import {
  StyledAction,
  StyledSkillCard,
  StyledSkillName,
  StyledStatus,
  StyledType,
} from './SkillCard.styles';

export interface SkillCardProps {
  name: string;
  type: string;
  /** Where the card navigates to. */
  to: string;
  /** `continue` marks a path the user has started. */
  variant: 'continue' | 'explore';
}

export const SkillCard = ({ name, type, to, variant }: SkillCardProps) => {
  const isContinue = variant === 'continue';
  return (
    <StyledSkillCard to={to}>
      <SkillIllustration name={name} type={type} />
      <div>
        <StyledSkillName>{name}</StyledSkillName>
        {isContinue ? (
          <StyledStatus>Currently learning</StyledStatus>
        ) : (
          <StyledType>{type}</StyledType>
        )}
      </div>
      <StyledAction>{isContinue ? 'Continue Learning' : 'Start Learning'}</StyledAction>
    </StyledSkillCard>
  );
};
