import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { ReactElement } from 'react';
import { ThemeProvider } from 'styled-components';
import { describe, expect, it, vi } from 'vitest';
import { theme } from '@/theme';
import { AssistantHeader } from '../AssistantHeader';
import { MessageInput } from '../MessageInput';
import { MessageItem } from '../MessageItem';
import { MessageList } from '../MessageList';
import { TypingIndicator } from '../TypingIndicator';

const renderUi = (ui: ReactElement) => render(<ThemeProvider theme={theme}>{ui}</ThemeProvider>);

describe('AssistantHeader', () => {
  it('names the panel and says the chat is not saved', () => {
    renderUi(<AssistantHeader titleId="t" />);
    expect(screen.getByRole('heading', { name: 'AI Learning Assistant' })).toHaveAttribute(
      'id',
      't',
    );
    expect(screen.getByText(/not saved/i)).toBeInTheDocument();
  });
});

describe('TypingIndicator', () => {
  it('announces that the assistant is typing', () => {
    renderUi(<TypingIndicator />);
    expect(screen.getByRole('status', { name: 'The assistant is typing' })).toBeInTheDocument();
  });
});

describe('MessageItem', () => {
  it('labels the author', () => {
    renderUi(<MessageItem role="user" content="Hello" />);
    expect(screen.getByText('You')).toBeInTheDocument();
    expect(screen.getByText('Hello')).toBeInTheDocument();
  });

  it('renders fenced code as a code block', () => {
    renderUi(<MessageItem role="assistant" content={'Try:\n```go\nx := 1\n```'} />);
    expect(screen.getByText('Assistant')).toBeInTheDocument();
    expect(screen.getByText('Try:')).toBeInTheDocument();
    const code = screen.getByText('x := 1');
    expect(code.tagName).toBe('CODE');
    expect(code).toHaveAttribute('data-language', 'go');
  });

  it('shows markup as text, not as elements', () => {
    const { container } = renderUi(
      <MessageItem role="assistant" content={'<img src=x onerror="alert(1)">'} />,
    );
    expect(container.querySelector('img')).toBeNull();
    expect(screen.getByText('<img src=x onerror="alert(1)">')).toBeInTheDocument();
  });
});

describe('MessageList', () => {
  const messages = [
    { id: 'a1', role: 'assistant' as const, content: 'Welcome' },
    { id: 'u1', role: 'user' as const, content: 'Question' },
  ];

  it('is a labelled live log with every message in order', () => {
    renderUi(<MessageList messages={messages} waiting={false} error={null} onRetry={vi.fn()} />);
    const log = screen.getByRole('log', { name: 'Conversation' });
    expect(log).toHaveAttribute('aria-live', 'polite');
    expect(screen.getAllByRole('listitem').map((li) => li.textContent)).toEqual([
      'AssistantWelcome',
      'YouQuestion',
    ]);
  });

  it('shows the typing indicator while waiting', () => {
    renderUi(<MessageList messages={[]} waiting error={null} onRetry={vi.fn()} />);
    expect(screen.getByRole('status')).toBeInTheDocument();
  });

  it('shows the error with a retry button', async () => {
    const onRetry = vi.fn();
    renderUi(
      <MessageList messages={messages} waiting={false} error="It broke" onRetry={onRetry} />,
    );
    expect(screen.getByRole('alert')).toHaveTextContent('It broke');
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });
});

describe('MessageInput', () => {
  it('sends on click, with the code option, and clears the box', async () => {
    const onSend = vi.fn();
    renderUi(<MessageInput disabled={false} onSend={onSend} />);
    await userEvent.type(screen.getByLabelText('Message to the assistant'), 'What is a loop?');
    await userEvent.click(screen.getByRole('button', { name: 'Send' }));
    expect(onSend).toHaveBeenCalledWith('What is a loop?', true);
    expect(screen.getByLabelText('Message to the assistant')).toHaveValue('');
  });

  it('sends on Enter and adds a line on Shift+Enter', async () => {
    const onSend = vi.fn();
    renderUi(<MessageInput disabled={false} onSend={onSend} />);
    const box = screen.getByLabelText('Message to the assistant');
    await userEvent.type(box, 'line one{Shift>}{Enter}{/Shift}line two');
    expect(onSend).not.toHaveBeenCalled();
    expect(box).toHaveValue('line one\nline two');
    await userEvent.type(box, '{Enter}');
    expect(onSend).toHaveBeenCalledWith('line one\nline two', true);
  });

  it('passes false when the code option is off', async () => {
    const onSend = vi.fn();
    renderUi(<MessageInput disabled={false} onSend={onSend} />);
    await userEvent.click(screen.getByRole('checkbox', { name: 'Include my current code' }));
    await userEvent.type(screen.getByLabelText('Message to the assistant'), 'hi{Enter}');
    expect(onSend).toHaveBeenCalledWith('hi', false);
  });

  it('does not send blank text', async () => {
    const onSend = vi.fn();
    renderUi(<MessageInput disabled={false} onSend={onSend} />);
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled();
    await userEvent.type(screen.getByLabelText('Message to the assistant'), '   {Enter}');
    expect(onSend).not.toHaveBeenCalled();
  });

  it('is disabled while the assistant is busy', () => {
    renderUi(<MessageInput disabled onSend={vi.fn()} />);
    expect(screen.getByLabelText('Message to the assistant')).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled();
  });

  it('limits the message length', () => {
    renderUi(<MessageInput disabled={false} onSend={vi.fn()} />);
    expect(screen.getByLabelText('Message to the assistant')).toHaveAttribute('maxlength', '4000');
  });
});
