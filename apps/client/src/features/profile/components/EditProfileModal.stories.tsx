import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { EditProfileModal } from './EditProfileModal';

const client = new QueryClient();

const meta = {
  title: 'Features/Profile/EditProfileModal',
  component: EditProfileModal,
  decorators: [
    (Story) => (
      <QueryClientProvider client={client}>
        <Story />
      </QueryClientProvider>
    ),
  ],
  args: {
    open: true,
    profile: {
      first_name: 'Ada',
      last_name: 'Lovelace',
      email: 'ada@example.com',
      username: 'ada',
    },
    onClose: () => {},
    onSuccess: () => {},
  },
} satisfies Meta<typeof EditProfileModal>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Open: Story = {};
