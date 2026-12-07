import type { Meta, StoryObj } from '@storybook/react-vite';
import { ProfileDetails } from './ProfileDetails';

const meta = {
  title: 'Features/Profile/ProfileDetails',
  component: ProfileDetails,
  args: {
    profile: {
      first_name: 'Ada',
      last_name: 'Lovelace',
      email: 'ada@example.com',
      username: 'ada',
    },
    onEdit: () => {},
  },
} satisfies Meta<typeof ProfileDetails>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const NoUsername: Story = {
  args: {
    profile: {
      first_name: 'Ada',
      last_name: 'Lovelace',
      email: 'ada@example.com',
      username: null,
    },
  },
};
