import styled from 'styled-components';

export const StyledHeader = styled.header`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
`;

export const StyledTitle = styled.h1`
  margin: 0;
  overflow-wrap: anywhere;
`;

export const StyledSubtitle = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;
