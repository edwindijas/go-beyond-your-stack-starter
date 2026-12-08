import { StyledWelcome, StyledWelcomeText, StyledWelcomeTitle } from './WelcomeSection.styles';

export interface WelcomeSectionProps {
  /** First name of the user. Omitted while it is unknown. */
  name?: string;
  subtitle: string;
}

export const WelcomeSection = ({ name, subtitle }: WelcomeSectionProps) => (
  <StyledWelcome>
    <StyledWelcomeTitle>{name ? `Welcome back, ${name}` : 'Welcome back'}</StyledWelcomeTitle>
    <StyledWelcomeText>{subtitle}</StyledWelcomeText>
  </StyledWelcome>
);
