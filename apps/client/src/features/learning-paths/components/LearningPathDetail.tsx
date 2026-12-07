import { EXISTING_PATH_PROGRESS, NEW_PATH_PROGRESS } from '../utils/dummyProgress';
import { LISTING_ROUTE } from '../utils/paths';
import {
  StyledBackLink,
  StyledDetail,
  StyledHeader,
  StyledOverview,
  StyledPanel,
  StyledPanelTitle,
  StyledPrimaryButton,
  StyledSubtitle,
  StyledTitle,
} from './LearningPathDetail.styles';
import { ProgressBar } from './ProgressBar';
import { SkillIllustration } from './SkillIllustration';

export interface LearningPathDetailProps {
  name: string;
  type: string;
  /** `existing` is a started path (`user_path`), `new` is a skill not yet started. */
  mode: 'new' | 'existing';
}

const overviewFor = (mode: 'new' | 'existing', name: string): string =>
  mode === 'existing'
    ? `Welcome back! You're already on your journey to mastering ${name}. Keep building on what you've learned, strengthen your understanding, and take the next step towards your goals. Every step forward counts!`
    : `Get ready to explore something new! This learning path will help you build your understanding of ${name}, starting with the fundamentals and gradually introducing more advanced concepts. Take your time, stay curious, and enjoy the journey of learning something new.`;

export const LearningPathDetail = ({ name, type, mode }: LearningPathDetailProps) => {
  const isExisting = mode === 'existing';
  const progress = isExisting ? EXISTING_PATH_PROGRESS : NEW_PATH_PROGRESS;
  return (
    <StyledDetail>
      <StyledBackLink to={LISTING_ROUTE}>← Back to Learning Paths</StyledBackLink>
      <StyledHeader>
        <SkillIllustration name={name} type={type} size={80} />
        <div>
          <StyledTitle>{name}</StyledTitle>
          <StyledSubtitle>
            {isExisting ? 'Continue your learning journey' : 'Start your learning journey'}
          </StyledSubtitle>
        </div>
      </StyledHeader>
      <StyledPanel aria-labelledby="overview-title">
        <StyledPanelTitle id="overview-title">Course Overview</StyledPanelTitle>
        <StyledOverview>{overviewFor(mode, name)}</StyledOverview>
      </StyledPanel>
      <StyledPanel aria-labelledby="progress-title">
        <StyledPanelTitle id="progress-title">Learning Progress</StyledPanelTitle>
        <ProgressBar {...progress} />
      </StyledPanel>
      <StyledPrimaryButton type="button">
        {isExisting ? 'Continue Learning' : 'Start Learning'}
      </StyledPrimaryButton>
    </StyledDetail>
  );
};
