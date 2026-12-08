import { language as languageFacet } from '@codemirror/language';
import { EditorView } from '@codemirror/view';
import { render, screen, waitFor } from '@testing-library/react';
import { ThemeProvider } from 'styled-components';
import { vi } from 'vitest';
import { theme } from '@/theme';
import { CodeEditor, type CodeEditorProps } from '../CodeEditor';

const renderEditor = (props: Partial<CodeEditorProps> = {}) => {
  const result = render(
    <ThemeProvider theme={theme}>
      <CodeEditor value="" language="python" label="Solution code" onChange={() => {}} {...props} />
    </ThemeProvider>,
  );
  const content = result.container.querySelector<HTMLElement>('.cm-content');
  if (!content) throw new Error('editor content not rendered');
  const view = EditorView.findFromDOM(result.container)!;
  return { ...result, content, view };
};

const languageName = (view: EditorView) => view.state.facet(languageFacet)?.name ?? null;

describe('CodeEditor', () => {
  beforeAll(() => {
    // CodeMirror measures layout through these, which jsdom does not implement.
    const rect = { x: 0, y: 0, width: 0, height: 0, top: 0, left: 0, right: 0, bottom: 0 };
    const rects = Object.assign([], { item: () => null });
    Range.prototype.getClientRects = () => rects as unknown as DOMRectList;
    Range.prototype.getBoundingClientRect = () => rect as DOMRect;
  });

  it('exposes the accessible label on the editing area', () => {
    const { content } = renderEditor({ label: 'Python solution' });
    expect(content).toHaveAttribute('aria-label', 'Python solution');
    expect(screen.getByLabelText('Python solution')).toBe(content);
  });

  it('shows the placeholder when empty', () => {
    const { container } = renderEditor({ placeholder: '# Write your solution' });
    expect(container.querySelector('.cm-placeholder')).toHaveTextContent('# Write your solution');
  });

  it('renders the initial value', () => {
    const { content } = renderEditor({ value: 'print(1)' });
    expect(content).toHaveTextContent('print(1)');
  });

  it('calls onChange with the new text on edits', () => {
    const onChange = vi.fn();
    const { view } = renderEditor({ onChange });
    view.dispatch({ changes: { from: 0, insert: 'abc' } });
    expect(onChange).toHaveBeenLastCalledWith('abc');
  });

  it('does not call onChange when the value prop changes', () => {
    const onChange = vi.fn();
    const { rerender, content } = renderEditor({ onChange, value: 'a' });
    rerender(
      <ThemeProvider theme={theme}>
        <CodeEditor value="b" language="python" label="Solution code" onChange={onChange} />
      </ThemeProvider>,
    );
    expect(content).toHaveTextContent('b');
    expect(onChange).toHaveBeenCalledTimes(1);
    expect(onChange).toHaveBeenCalledWith('b');
  });

  it('is editable when enabled and read-only when disabled', () => {
    const enabled = renderEditor();
    expect(enabled.content).toHaveAttribute('contenteditable', 'true');
    enabled.unmount();

    const disabled = renderEditor({ disabled: true });
    expect(disabled.content).toHaveAttribute('contenteditable', 'false');
    expect(disabled.view.state.readOnly).toBe(true);
  });

  it.each([
    ['python', 'python'],
    ['java', 'java'],
    ['cpp', 'cpp'],
    ['go', 'go'],
  ])('loads the %s language pack', async (id, name) => {
    const { view } = renderEditor({ language: id });
    await waitFor(() => expect(languageName(view)).toBe(name));
  });

  it('falls back to plain text for an unknown language', async () => {
    const { view } = renderEditor({ language: 'brainfuck', value: 'x' });
    await new Promise((r) => setTimeout(r, 50));
    expect(languageName(view)).toBeNull();
    expect(view.state.doc.toString()).toBe('x');
  });
});
