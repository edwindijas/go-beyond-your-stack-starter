import styled from 'styled-components';

export const StyledPanel = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
  padding: ${({ theme }) => theme.spacing.md};
  background: ${({ theme }) => theme.colors.surface};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: 8px;
`;

export const StyledHeading = styled.h2`
  margin: 0;
  font-size: 18px;
  color: ${({ theme }) => theme.colors.text};
`;

export const StyledMeta = styled.p`
  margin: 0;
  font-size: 14px;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledFeedback = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.text};
  white-space: pre-wrap;
  overflow-wrap: anywhere;
`;

export const StyledSection = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
`;

export const StyledListTitle = styled.h3`
  margin: 0;
  font-size: 14px;
  color: ${({ theme }) => theme.colors.text};
`;

export const StyledList = styled.ul`
  margin: 0;
  padding-left: ${({ theme }) => theme.spacing.lg};
`;

export const StyledItem = styled.li`
  color: ${({ theme }) => theme.colors.text};
  overflow-wrap: anywhere;
`;
