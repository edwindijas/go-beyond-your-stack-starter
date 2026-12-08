import { StyledIllustration } from './LearningIllustration.styles';

/** Rising steps with a flag on top: learning and progress. Decorative. */
export const LearningIllustration = () => (
  <StyledIllustration viewBox="0 0 160 120" fill="none" aria-hidden="true" focusable="false">
    <path d="M10 108h140" stroke="currentColor" strokeWidth="3" strokeLinecap="round" />
    <rect x="22" y="84" width="30" height="24" rx="3" stroke="currentColor" strokeWidth="3" />
    <rect x="62" y="62" width="30" height="46" rx="3" stroke="currentColor" strokeWidth="3" />
    <rect x="102" y="40" width="30" height="68" rx="3" stroke="currentColor" strokeWidth="3" />
    <path d="M117 40V14l20 8-20 8" stroke="currentColor" strokeWidth="3" strokeLinejoin="round" />
    <circle cx="37" cy="68" r="4" fill="currentColor" />
    <circle cx="77" cy="46" r="4" fill="currentColor" />
  </StyledIllustration>
);
