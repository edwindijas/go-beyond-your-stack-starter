import styled from 'styled-components';

export const StyledSection = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
  scroll-margin-top: ${({ theme }) => theme.spacing.md};
`;

export const StyledHeader = styled.div`
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledHeading = styled.h2`
  margin: 0;
  font-size: 1.125rem;
`;

export const StyledList = styled.dl`
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: ${({ theme }) => theme.spacing.md} ${({ theme }) => theme.spacing.lg};
  margin: 0;
  padding: ${({ theme }) => theme.spacing.md};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};

  @media (max-width: 559px) {
    grid-template-columns: minmax(0, 1fr);
  }
`;

export const StyledRow = styled.div`
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
`;

export const StyledTerm = styled.dt`
  font-size: 0.8125rem;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledValue = styled.dd<{ $placeholder?: boolean }>`
  margin: 0;
  overflow-wrap: anywhere;
  color: ${({ theme, $placeholder }) =>
    $placeholder ? theme.colors.mutedText : theme.colors.text};
`;

export const StyledForm = styled.form`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
  padding: ${({ theme }) => theme.spacing.md};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
`;

export const StyledFieldGrid = styled.div`
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: ${({ theme }) => theme.spacing.md};

  @media (max-width: 559px) {
    grid-template-columns: minmax(0, 1fr);
  }
`;

export const StyledFormError = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.danger};
`;

export const StyledActions = styled.div`
  display: flex;
  justify-content: flex-end;
  gap: ${({ theme }) => theme.spacing.sm};
`;
