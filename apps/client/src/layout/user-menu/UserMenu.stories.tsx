import type { Meta, StoryObj } from '@storybook/react-vite';
import { MemoryRouter } from 'react-router';
import { UserMenu } from './UserMenu';

const meta = {
  title: 'Layout/UserMenu',
  component: UserMenu,
  args: { name: 'Ada Lovelace', initials: 'AL', onLogout: () => undefined },
  decorators: [
    (Story) => (
      <MemoryRouter>
        <div style={{ width: 248, marginTop: 220 }}>
          <Story />
        </div>
      </MemoryRouter>
    ),
  ],
} satisfies Meta<typeof UserMenu>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const LogoutPending: Story = { args: { logoutPending: true } };
