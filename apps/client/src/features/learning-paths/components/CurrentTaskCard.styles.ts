import styled from 'styled-components';

export const StyledCurrentCard = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
  padding: ${({ theme }) => theme.spacing.lg};
  background: ${({ theme }) => theme.colors.background};
  border: 3px solid ${({ theme }) => theme.colors.inverse};
  border-radius: ${({ theme }) => theme.spacing.sm};
`;

export const StyledCurrentTag = styled.span`
  align-self: flex-start;
  padding: ${({ theme }) => `${theme.spacing.xs} ${theme.spacing.sm}`};
  color: ${({ theme }) => theme.colors.background};
  background: ${({ theme }) => theme.colors.inverse};
  border-radius: 999px;
  font-size: 12px;
  font-weight: 700;
  text-transform: uppercase;
`;

export const StyledCurrentTitle = styled.h2`
  margin: 0;
`;

export const StyledCurrentText = styled.p`
  margin: 0;
`;

export const StyledMeta = styled.dl`
  display: flex;
  flex-wrap: wrap;
  gap: ${({ theme }) => theme.spacing.md};
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};

  dd {
    margin: 0;
    color: ${({ theme }) => theme.colors.text};
  }
`;

export const StyledActionButton = styled.button`
  align-self: flex-start;
  padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
  color: ${({ theme }) => theme.colors.background};
  background: ${({ theme }) => theme.colors.inverse};
  border: 0;
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: pointer;
`;
