import fc from 'fast-check';
import { describe, expect, it } from 'vitest';
import { parseMessageBlocks } from '../messageBlocks';

describe('parseMessageBlocks', () => {
  it('returns plain text as one block', () => {
    expect(parseMessageBlocks('Hello\nworld')).toEqual([{ type: 'text', text: 'Hello\nworld' }]);
  });

  it('returns nothing for empty text', () => {
    expect(parseMessageBlocks('')).toEqual([]);
  });

  it('splits prose and a fenced block', () => {
    const out = parseMessageBlocks('Try this:\n```go\nx := 1\n```\nThen run it.');
    expect(out).toEqual([
      { type: 'text', text: 'Try this:' },
      { type: 'code', language: 'go', text: 'x := 1' },
      { type: 'text', text: 'Then run it.' },
    ]);
  });

  it('handles a fence without a language and several blocks', () => {
    const out = parseMessageBlocks('```\na\n```\nmid\n```py\nb\n```');
    expect(out.map((b) => b.type)).toEqual(['code', 'text', 'code']);
    expect(out[0]).toMatchObject({ language: '', text: 'a' });
    expect(out[2]).toMatchObject({ language: 'py', text: 'b' });
  });

  it('runs an unclosed fence to the end', () => {
    expect(parseMessageBlocks('```js\nlet a = 1;\nlet b = 2;')).toEqual([
      { type: 'code', language: 'js', text: 'let a = 1;\nlet b = 2;' },
    ]);
  });

  it('does not treat inline backticks as a fence', () => {
    expect(parseMessageBlocks('use ```x``` inline')).toEqual([
      { type: 'text', text: 'use ```x``` inline' },
    ]);
  });

  it('keeps markup as text', () => {
    expect(parseMessageBlocks('<script>alert(1)</script>')).toEqual([
      { type: 'text', text: '<script>alert(1)</script>' },
    ]);
  });

  it('never throws and never invents characters', () => {
    fc.assert(
      fc.property(fc.string({ maxLength: 300 }), (input) => {
        const joined = parseMessageBlocks(input)
          .map((b) => b.text)
          .join('');
        const strip = (s: string) => s.replace(/[\s`]/g, '');
        expect(strip(joined).length).toBeLessThanOrEqual(strip(input).length);
      }),
    );
  });
});
