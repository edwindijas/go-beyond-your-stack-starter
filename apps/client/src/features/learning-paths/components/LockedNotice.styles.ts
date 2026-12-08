import styled from 'styled-components';

export const StyledLockedNotice = styled.section`
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: ${({ theme }) => theme.spacing.md};
  padding: ${({ theme }) => theme.spacing.lg};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.xs};
`;

export const StyledLockedTitle = styled.h1`
  margin: 0;
`;

export const StyledLockedMessage = styled.p`
  margin: 0;
  overflow-wrap: anywhere;
`;

export const StyledLockedButton = styled.button`
  padding: ${({ theme }) => theme.spacing.md} ${({ theme }) => theme.spacing.lg};
  font: inherit;
  font-weight: 600;
  color: ${({ theme }) => theme.colors.background};
  background: ${({ theme }) => theme.colors.inverse};
  border: 0;
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: pointer;
`;
