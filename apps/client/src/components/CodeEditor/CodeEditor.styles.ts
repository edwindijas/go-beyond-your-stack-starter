import styled from 'styled-components';

export const StyledCodeEditor = styled.div<{ $minLines: number; $disabled: boolean }>`
  width: 100%;
  min-width: 0;
  max-width: 100%;
  overflow: hidden;
  color: ${({ theme }) => theme.colors.text};
  background: ${({ $disabled, theme }) =>
    $disabled ? theme.colors.surface : theme.colors.background};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};

  &:focus-within {
    outline: 2px solid ${({ theme }) => theme.colors.text};
    outline-offset: 1px;
  }

  .cm-editor {
    background: ${({ $disabled, theme }) =>
      $disabled ? theme.colors.surface : theme.colors.background};
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 14px;
  }

  .cm-editor.cm-focused {
    outline: none;
  }

  .cm-scroller {
    overflow: auto;
    line-height: 1.5;
    font-family: inherit;
  }

  .cm-content {
    min-height: ${({ $minLines }) => `${$minLines * 1.5}em`};
    padding: ${({ theme }) => theme.spacing.sm} 0;
  }

  .cm-gutters {
    color: ${({ theme }) => theme.colors.mutedText};
    background: ${({ theme }) => theme.colors.surface};
    border-right: 1px solid ${({ theme }) => theme.colors.border};
  }

  .cm-gutter {
    min-height: ${({ $minLines }) => `${$minLines * 1.5}em`};
  }

  .cm-placeholder {
    color: ${({ theme }) => theme.colors.mutedText};
  }

  .cm-activeLine,
  .cm-activeLineGutter {
    background: transparent;
  }
`;
