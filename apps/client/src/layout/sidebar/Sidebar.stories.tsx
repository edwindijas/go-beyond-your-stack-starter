import type { Meta, StoryObj } from '@storybook/react-vite';
import { MemoryRouter } from 'react-router';
import { Sidebar } from './Sidebar';

const meta = {
  title: 'Layout/Sidebar',
  component: Sidebar,
  args: { user: { name: 'Ada Lovelace', initials: 'AL' }, onLogout: () => undefined },
  decorators: [
    (Story) => (
      <MemoryRouter initialEntries={['/skills']}>
        <div style={{ height: '100vh' }}>
          <Story />
        </div>
      </MemoryRouter>
    ),
  ],
} satisfies Meta<typeof Sidebar>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const LogoutPending: Story = { args: { logoutPending: true } };
