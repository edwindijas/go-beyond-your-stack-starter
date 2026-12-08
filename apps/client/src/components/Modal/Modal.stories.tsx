import { useState } from 'react';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { Text } from '../Text';
import { Modal } from './Modal';
import type { ModalProps } from './Modal';

const ModalDemo = (args: ModalProps) => {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button type="button" onClick={() => setOpen(true)}>
        Open modal
      </button>
      <Modal
        {...args}
        open={open}
        onClose={() => setOpen(false)}
        footer={
          <>
            <button type="button" onClick={() => setOpen(false)}>
              Cancel
            </button>
            <button type="button" onClick={() => setOpen(false)}>
              Save
            </button>
          </>
        }
      >
        <Text>Content inside the modal.</Text>
      </Modal>
    </>
  );
};

const meta = {
  title: 'Components/Modal',
  component: Modal,
} satisfies Meta<typeof Modal>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { open: true, title: 'Modal title', onClose: () => {}, children: null },
  render: (args) => <ModalDemo {...args} />,
};

export const EscapeAndBackdropBlocked: Story = {
  args: {
    open: true,
    title: 'Modal title',
    onClose: () => {},
    children: null,
    dismissOnBackdrop: false,
    dismissOnEscape: false,
  },
  render: (args) => <ModalDemo {...args} />,
};
