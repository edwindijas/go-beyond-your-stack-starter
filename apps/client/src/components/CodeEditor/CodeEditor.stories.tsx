import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { CodeEditor, type CodeEditorProps } from './CodeEditor';

const Controlled = (args: CodeEditorProps) => {
  const [value, setValue] = useState(args.value);
  return <CodeEditor {...args} value={value} onChange={setValue} />;
};

const meta = {
  title: 'Components/CodeEditor',
  component: CodeEditor,
  args: {
    value: 'def add(a, b):\n    return a + b\n',
    language: 'python',
    label: 'Solution code',
    onChange: () => {},
  },
  render: (args) => <Controlled {...args} />,
} satisfies Meta<typeof CodeEditor>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Python: Story = {};
export const Go: Story = {
  args: { language: 'go', value: 'func add(a, b int) int {\n\treturn a + b\n}\n' },
};
export const Empty: Story = {
  args: { value: '', placeholder: '# Write your solution here' },
};
export const Disabled: Story = { args: { disabled: true } };
export const UnknownLanguage: Story = { args: { language: 'brainfuck' } };
