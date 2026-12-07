import type { Meta, StoryObj } from '@storybook/react-vite';
import { MemoryRouter } from 'react-router';
import { SkillsIcon } from '../icons';
import { NavItem } from './NavItem';

const meta = {
  title: 'Layout/NavItem',
  component: NavItem,
  args: { label: 'My Skills', to: '/skills', Icon: SkillsIcon },
  decorators: [
    (Story, { parameters }) => (
      <MemoryRouter initialEntries={[parameters.route ?? '/']}>
        <div style={{ width: 248 }}>
          <Story />
        </div>
      </MemoryRouter>
    ),
  ],
} satisfies Meta<typeof NavItem>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Inactive: Story = { parameters: { route: '/dashboard' } };
export const Active: Story = { parameters: { route: '/skills' } };
