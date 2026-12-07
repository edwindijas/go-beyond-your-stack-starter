import styled from 'styled-components';

export const StyledFrame = styled.div`
  min-height: 100vh;
  display: flex;
  flex-direction: column;
`;

export const StyledHeader = styled.header`
  padding: ${({ theme }) => `${theme.spacing.md} ${theme.spacing.lg}`};
  border-bottom: 1px solid ${({ theme }) => theme.colors.border};
  font-weight: 600;
`;

export const StyledMain = styled.main`
  flex: 1;
  padding: ${({ theme }) => theme.spacing.lg};
`;
