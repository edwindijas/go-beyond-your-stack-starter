import { Link } from 'react-router';
import styled from 'styled-components';

/** Below this width the assistant moves to its own tab. */
const NARROW = '@media (max-width: 1100px)';

export type TaskView = 'task' | 'assistant';

/** Task on the left, assistant on the right. Stacked, with a tab bar, on narrow screens. */
export const StyledTaskLayout = styled.div`
  display: grid;
  grid-template-columns: minmax(0, 1fr) 380px;
  gap: ${({ theme }) => theme.spacing.lg};
  align-items: start;
  width: 100%;
  max-width: 1360px;
  min-width: 0;

  ${NARROW} {
    grid-template-columns: minmax(0, 1fr);
  }
`;

export const StyledTaskPage = styled.div<{ $view: TaskView }>`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.lg};
  width: 100%;
  max-width: 960px;
  min-width: 0;

  ${NARROW} {
    display: ${({ $view }) => ($view === 'task' ? 'flex' : 'none')};
  }
`;

/** Pinned beside the task. The chat list scrolls inside it. */
export const StyledAssistantPane = styled.aside<{ $view: TaskView }>`
  position: sticky;
  top: ${({ theme }) => theme.spacing.md};
  height: calc(100dvh - 2 * ${({ theme }) => theme.spacing.lg});
  min-height: 420px;
  min-width: 0;

  ${NARROW} {
    position: static;
    display: ${({ $view }) => ($view === 'assistant' ? 'block' : 'none')};
    height: calc(100dvh - 160px);
  }
`;

/** Task and assistant tabs. Shown on narrow screens only. */
export const StyledViewTabs = styled.div`
  display: none;
  gap: ${({ theme }) => theme.spacing.sm};

  ${NARROW} {
    display: flex;
  }
`;

export const StyledViewTab = styled.button`
  flex: 1;
  padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
  font: inherit;
  font-weight: 600;
  color: ${({ theme }) => theme.colors.text};
  background: ${({ theme }) => theme.colors.background};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: pointer;

  &[aria-selected='true'] {
    color: ${({ theme }) => theme.colors.background};
    background: ${({ theme }) => theme.colors.inverse};
  }
`;

export const StyledReadingColumn = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.lg};
  max-width: 75ch;
  min-width: 0;
`;

export const StyledStateBlock = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
  max-width: 75ch;
  padding: ${({ theme }) => theme.spacing.lg};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
  background: ${({ theme }) => theme.colors.surface};
`;

export const StyledStateText = styled.p`
  margin: 0;
`;

export const StyledBackLink = styled(Link)`
  align-self: flex-start;
  color: ${({ theme }) => theme.colors.text};
  font-weight: 600;
`;
