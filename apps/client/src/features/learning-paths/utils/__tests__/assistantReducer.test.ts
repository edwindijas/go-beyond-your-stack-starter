import { describe, expect, it } from 'vitest';
import {
  assistantReducer,
  initialAssistantState,
  isBusy,
  type AssistantState,
} from '../assistantReducer';

const user = { id: 'u1', role: 'user' as const, content: 'q' };
const reply = { id: 'a1', role: 'assistant' as const, content: 'a' };

describe('assistantReducer', () => {
  it('starts initializing with no messages', () => {
    expect(initialAssistantState).toEqual({ messages: [], status: 'initializing', error: null });
  });

  it('keeps initializing when the introduction is requested', () => {
    expect(assistantReducer(initialAssistantState, { type: 'requested' }).status).toBe(
      'initializing',
    );
  });

  it('becomes ready with the introduction', () => {
    const s = assistantReducer(initialAssistantState, { type: 'replied', message: reply });
    expect(s).toEqual({ messages: [reply], status: 'ready', error: null });
  });

  it('goes sending, responding, ready for a question', () => {
    let s: AssistantState = { messages: [reply], status: 'ready', error: null };
    s = assistantReducer(s, { type: 'user-sent', message: user });
    expect(s.status).toBe('sending');
    expect(s.messages).toEqual([reply, user]);
    s = assistantReducer(s, { type: 'requested' });
    expect(s.status).toBe('responding');
    s = assistantReducer(s, { type: 'replied', message: { ...reply, id: 'a2' } });
    expect(s.status).toBe('ready');
    expect(s.messages).toHaveLength(3);
  });

  it('keeps the messages when a request fails and can retry', () => {
    const sending: AssistantState = { messages: [reply, user], status: 'responding', error: null };
    const failed = assistantReducer(sending, { type: 'failed', error: 'boom' });
    expect(failed).toEqual({ messages: [reply, user], status: 'error', error: 'boom' });
    const retried = assistantReducer(failed, { type: 'retry' });
    expect(retried).toEqual({ messages: [reply, user], status: 'sending', error: null });
  });

  it('retries a failed introduction as initializing', () => {
    const failed = assistantReducer(initialAssistantState, { type: 'failed', error: 'x' });
    expect(assistantReducer(failed, { type: 'retry' }).status).toBe('initializing');
  });

  it('isBusy is true only while a request runs', () => {
    expect(
      (['initializing', 'ready', 'sending', 'responding', 'error'] as const).map(isBusy),
    ).toEqual([true, false, true, true, false]);
  });
});
