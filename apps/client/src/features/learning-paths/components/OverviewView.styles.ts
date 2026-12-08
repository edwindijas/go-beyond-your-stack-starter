import styled from 'styled-components';

const DESKTOP = '@media (min-width: 1024px)';

/** Fills the content area. */
export const StyledPage = styled.div`
  width: 100%;
  min-width: 0;
`;

/** Content and assistant: roughly 70% and 30% on desktop, one column below. */
export const StyledLayout = styled.div<{ $assistantOpen: boolean }>`
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: ${({ theme }) => theme.spacing.lg};
  ${DESKTOP} {
    grid-template-columns: ${({ $assistantOpen }) =>
      $assistantOpen ? 'minmax(0, 7fr) minmax(320px, 3fr)' : 'minmax(0, 1fr)'};
  }
`;

export const StyledMain = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.lg};
  min-width: 0;
`;

export const StyledPlan = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledNotice = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledConfirmation = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.success};
  font-weight: 600;
`;

export const StyledInlineError = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.danger};
`;
