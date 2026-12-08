import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { ASSISTANT_LIMITS } from '../../schemas/assistantSchemas';
import { buildHistory, type ChatMessage } from '../assistantHistory';

const messageArb = fc.record({
  id: fc.uuid(),
  role: fc.constantFrom<'user' | 'assistant'>('user', 'assistant'),
  content: fc.string({ minLength: 1, maxLength: 6000 }).filter((s) => s.trim() !== ''),
});

describe('buildHistory properties', () => {
  it('always stays within the server limits and keeps the newest message', () => {
    fc.assert(
      fc.property(
        fc.array(messageArb, { minLength: 1, maxLength: 60 }),
        (messages: ChatMessage[]) => {
          const out = buildHistory(messages);
          const total = out.reduce((n, m) => n + m.content.length, 0);
          const newest = messages[messages.length - 1];
          expect(out.length).toBeGreaterThan(0);
          expect(out.length).toBeLessThanOrEqual(ASSISTANT_LIMITS.maxMessages);
          expect(total).toBeLessThanOrEqual(ASSISTANT_LIMITS.maxTotalChars);
          expect(out.every((m) => m.content.length <= ASSISTANT_LIMITS.maxMessageChars)).toBe(true);
          expect(out.at(-1)?.role).toBe(newest?.role);
          expect(newest?.content.startsWith(out.at(-1)?.content ?? '')).toBe(true);
        },
      ),
    );
  });
});
