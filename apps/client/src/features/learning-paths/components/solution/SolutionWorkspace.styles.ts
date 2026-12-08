import styled from 'styled-components';

export const StyledWorkspace = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.lg};
`;

export const StyledWorkspaceTitle = styled.h2`
  margin: 0;
  font-size: 1.25rem;
  color: ${({ theme }) => theme.colors.text};
`;

export const StyledEmpty = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;
