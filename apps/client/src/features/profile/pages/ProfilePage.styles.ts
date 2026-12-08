import styled from 'styled-components';

export const StyledPage = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.lg};
`;

export const StyledPageHeader = styled.header`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
`;

export const StyledPageTitle = styled.h1`
  margin: 0;
`;

export const StyledSubtitle = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledDivider = styled.hr`
  width: 100%;
  margin: 0;
  border: 0;
  border-top: 1px solid ${({ theme }) => theme.colors.border};
`;

export const StyledLoading = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledErrorBlock = styled.div`
  display: flex;
  align-items: center;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledNotice = styled.div`
  position: sticky;
  top: 0;
  z-index: 1;
  background: ${({ theme }) => theme.colors.background};
`;
