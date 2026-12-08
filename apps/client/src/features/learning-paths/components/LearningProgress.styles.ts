import styled from 'styled-components';

export const StyledPanel = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
  padding: ${({ theme }) => theme.spacing.lg};
  background: ${({ theme }) => theme.colors.surface};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
`;

export const StyledPanelTitle = styled.h2`
  margin: 0;
  font-size: 18px;
`;

export const StyledMeta = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;
