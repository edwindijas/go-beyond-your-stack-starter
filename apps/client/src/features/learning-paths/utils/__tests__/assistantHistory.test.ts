import { describe, expect, it } from 'vitest';
import { ASSISTANT_LIMITS } from '../../schemas/assistantSchemas';
import { buildHistory, limitCode, type ChatMessage } from '../assistantHistory';

const msg = (id: number, role: 'user' | 'assistant', content: string): ChatMessage => ({
  id: String(id),
  role,
  content,
});

describe('buildHistory', () => {
  it('maps messages to role and content, dropping ids', () => {
    expect(buildHistory([msg(1, 'assistant', 'hi'), msg(2, 'user', 'q')])).toEqual([
      { role: 'assistant', content: 'hi' },
      { role: 'user', content: 'q' },
    ]);
  });

  it('returns an empty list for an empty conversation', () => {
    expect(buildHistory([])).toEqual([]);
  });

  it('cuts a long message to the per-message limit', () => {
    const [m] = buildHistory([
      msg(1, 'assistant', 'x'.repeat(ASSISTANT_LIMITS.maxMessageChars + 50)),
    ]);
    expect(m?.content).toHaveLength(ASSISTANT_LIMITS.maxMessageChars);
  });

  it('keeps the newest messages when there are too many', () => {
    const all = Array.from({ length: 40 }, (_, i) => msg(i, i % 2 ? 'assistant' : 'user', `m${i}`));
    const out = buildHistory(all);
    expect(out).toHaveLength(ASSISTANT_LIMITS.maxMessages);
    expect(out.at(-1)?.content).toBe('m39');
    expect(out[0]?.content).toBe('m10');
  });

  it('drops the oldest messages until the total fits', () => {
    const big = 'x'.repeat(ASSISTANT_LIMITS.maxMessageChars);
    const all = Array.from({ length: 14 }, (_, i) => msg(i, i % 2 ? 'assistant' : 'user', big));
    const out = buildHistory(all);
    const total = out.reduce((n, m) => n + m.content.length, 0);
    expect(total).toBeLessThanOrEqual(ASSISTANT_LIMITS.maxTotalChars);
    expect(out.length).toBeGreaterThan(1);
  });

  it('leaves out blank messages', () => {
    expect(buildHistory([msg(1, 'user', '   '), msg(2, 'user', 'real')])).toEqual([
      { role: 'user', content: 'real' },
    ]);
  });
});

describe('limitCode', () => {
  it('omits blank code', () => {
    expect(limitCode('')).toBeUndefined();
    expect(limitCode('  \n ')).toBeUndefined();
  });

  it('keeps code as written', () => {
    expect(limitCode('  x := 1\n')).toBe('  x := 1\n');
  });

  it('cuts code to the server limit', () => {
    expect(limitCode('y'.repeat(ASSISTANT_LIMITS.maxCodeChars + 1))).toHaveLength(
      ASSISTANT_LIMITS.maxCodeChars,
    );
  });
});
