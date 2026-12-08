import type { Meta, StoryObj } from '@storybook/react-vite';
import { VerificationPanel } from './VerificationPanel';

const meta = {
  title: 'Learning paths/VerificationPanel',
  component: VerificationPanel,
} satisfies Meta<typeof VerificationPanel>;

export default meta;
type Story = StoryObj<typeof meta>;

export const NotReviewed: Story = { args: { hasPendingSubmission: true } };
export const NoSubmission: Story = { args: {} };
export const Verified: Story = {
  args: {
    hasPendingSubmission: false,
    result: {
      status: 'verified',
      outcome_achieved: true,
      feedback: 'Your solution handles the expected cases.',
      strengths: ['Clear naming'],
      improvements: [],
      suggestions: ['Add a test for empty input'],
      recommendations: ['Review error handling'],
    },
  },
};
