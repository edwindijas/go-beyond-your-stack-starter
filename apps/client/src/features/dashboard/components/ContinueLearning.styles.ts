import styled from 'styled-components';

export const StyledContinue = styled.section`
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledContinueText = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
  min-width: 0;
`;

export const StyledContinueTitle = styled.h2`
  margin: 0;
  font-size: 20px;
`;

export const StyledContinueBody = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
  overflow-wrap: anywhere;
`;
