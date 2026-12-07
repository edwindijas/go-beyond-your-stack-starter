import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { profileKeys } from '../hooks/profileKeys';
import { AddSkillModal } from './AddSkillModal';

const client = new QueryClient();
client.setQueryData(profileKeys.availableSkills, [
  { id: 1, name: 'Go', type: 'language' },
  { id: 2, name: 'React', type: 'framework' },
]);

const Demo = () => {
  const [open, setOpen] = useState(true);
  return (
    <QueryClientProvider client={client}>
      <button type="button" onClick={() => setOpen(true)}>
        Add skill
      </button>
      <AddSkillModal open={open} onClose={() => setOpen(false)} onSuccess={() => {}} />
    </QueryClientProvider>
  );
};

const meta = {
  title: 'Profile/AddSkillModal',
  component: AddSkillModal,
} satisfies Meta<typeof AddSkillModal>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { open: true, onClose: () => {}, onSuccess: () => {} },
  render: () => <Demo />,
};
