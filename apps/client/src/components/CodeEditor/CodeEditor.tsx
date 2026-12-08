import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands';
import { indentOnInput } from '@codemirror/language';
import { Compartment, EditorState, type Extension } from '@codemirror/state';
import {
  EditorView,
  keymap,
  lineNumbers,
  placeholder as placeholderExtension,
} from '@codemirror/view';
import { useEffect, useRef } from 'react';
import { StyledCodeEditor } from './CodeEditor.styles';

export interface CodeEditorProps {
  value: string;
  /** Language id: python, java, cpp or go. Any other id is plain text. */
  language: string;
  onChange: (value: string) => void;
  disabled?: boolean;
  /** Accessible name of the editing area. */
  label: string;
  minLines?: number;
  placeholder?: string;
}

const loadLanguage = async (language: string): Promise<Extension> => {
  switch (language) {
    case 'python':
      return (await import('@codemirror/lang-python')).python();
    case 'java':
      return (await import('@codemirror/lang-java')).java();
    case 'cpp':
      return (await import('@codemirror/lang-cpp')).cpp();
    case 'go':
      return (await import('@codemirror/lang-go')).go();
    default:
      return [];
  }
};

const safeLoadLanguage = async (language: string): Promise<Extension> => {
  try {
    return await loadLanguage(language);
  } catch {
    return [];
  }
};

export const CodeEditor = ({
  value,
  language,
  onChange,
  disabled = false,
  label,
  minLines = 15,
  placeholder = '',
}: CodeEditorProps) => {
  const hostRef = useRef<HTMLDivElement>(null);
  const viewRef = useRef<EditorView | null>(null);
  const onChangeRef = useRef(onChange);
  const initial = useRef({ value, disabled, label, placeholder });
  const compartments = useRef({
    language: new Compartment(),
    editable: new Compartment(),
    label: new Compartment(),
    placeholder: new Compartment(),
  });

  useEffect(() => {
    onChangeRef.current = onChange;
  }, [onChange]);

  useEffect(() => {
    const host = hostRef.current;
    if (!host) return;
    const c = compartments.current;
    const start = initial.current;
    const view = new EditorView({
      parent: host,
      state: EditorState.create({
        doc: start.value,
        extensions: [
          lineNumbers(),
          history(),
          indentOnInput(),
          // indentWithTab keeps focus in the editor and inserts indentation.
          keymap.of([indentWithTab, ...defaultKeymap, ...historyKeymap]),
          c.language.of([]),
          c.editable.of([
            EditorView.editable.of(!start.disabled),
            EditorState.readOnly.of(start.disabled),
          ]),
          c.label.of(EditorView.contentAttributes.of({ 'aria-label': start.label })),
          c.placeholder.of(placeholderExtension(start.placeholder)),
          EditorView.updateListener.of((update) => {
            if (update.docChanged) onChangeRef.current(update.state.doc.toString());
          }),
        ],
      }),
    });
    viewRef.current = view;
    return () => {
      view.destroy();
      viewRef.current = null;
    };
  }, []);

  useEffect(() => {
    let cancelled = false;
    void safeLoadLanguage(language).then((extension) => {
      if (cancelled) return;
      viewRef.current?.dispatch({
        effects: compartments.current.language.reconfigure(extension),
      });
    });
    return () => {
      cancelled = true;
    };
  }, [language]);

  useEffect(() => {
    const view = viewRef.current;
    if (view && view.state.doc.toString() !== value) {
      view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: value } });
    }
  }, [value]);

  useEffect(() => {
    const c = compartments.current;
    viewRef.current?.dispatch({
      effects: [
        c.editable.reconfigure([
          EditorView.editable.of(!disabled),
          EditorState.readOnly.of(disabled),
        ]),
        c.label.reconfigure(EditorView.contentAttributes.of({ 'aria-label': label })),
        c.placeholder.reconfigure(placeholderExtension(placeholder)),
      ],
    });
  }, [disabled, label, placeholder]);

  return <StyledCodeEditor ref={hostRef} $minLines={minLines} $disabled={disabled} />;
};
