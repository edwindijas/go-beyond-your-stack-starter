import styled from 'styled-components';

export const StyledEmpty = styled.section`
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: ${({ theme }) => theme.spacing.md};
  padding: ${({ theme }) => theme.spacing.xl} ${({ theme }) => theme.spacing.md};
  text-align: center;
`;

export const StyledEmptyTitle = styled.h2`
  margin: 0;
  font-size: 24px;
`;

export const StyledEmptyText = styled.p`
  max-width: 48ch;
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;
