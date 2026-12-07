import styled from 'styled-components';

export const StyledSection = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledHeader = styled.div`
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledHeading = styled.h2`
  margin: 0;
  font-size: 1.25rem;
`;

export const StyledEditButton = styled.button`
  padding: ${({ theme }) => theme.spacing.sm} ${({ theme }) => theme.spacing.md};
  font: inherit;
  font-weight: 600;
  color: ${({ theme }) => theme.colors.text};
  background: ${({ theme }) => theme.colors.background};
  border: 1px solid ${({ theme }) => theme.colors.inverse};
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: pointer;
`;

export const StyledList = styled.dl`
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: ${({ theme }) => theme.spacing.sm} ${({ theme }) => theme.spacing.lg};
  margin: 0;
`;

export const StyledRow = styled.div`
  display: contents;
`;

export const StyledTerm = styled.dt`
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledValue = styled.dd<{ $placeholder?: boolean }>`
  margin: 0;
  color: ${({ theme, $placeholder }) =>
    $placeholder ? theme.colors.mutedText : theme.colors.text};
`;
