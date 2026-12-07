// Validates: Requirements 10.1
const styleFiles = import.meta.glob('../**/*.styles.ts', {
  query: '?raw',
  import: 'default',
  eager: true,
}) as Record<string, string>;

const HEX_COLOR = /#(?:[0-9a-fA-F]{8}|[0-9a-fA-F]{6}|[0-9a-fA-F]{3})\b/g;

describe('layout styles use theme tokens only', () => {
  it('finds the layout style files', () => {
    expect(Object.keys(styleFiles).length).toBeGreaterThan(0);
  });

  it.each(Object.entries(styleFiles))('%s has no hex color literals', (_path, source) => {
    expect(source.match(HEX_COLOR) ?? []).toEqual([]);
  });
});
