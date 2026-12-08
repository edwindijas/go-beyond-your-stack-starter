import styled from 'styled-components';

export const StyledWelcome = styled.header`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
`;

export const StyledWelcomeTitle = styled.h2`
  margin: 0;
  font-size: 22px;
  overflow-wrap: anywhere;
`;

export const StyledWelcomeText = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;
