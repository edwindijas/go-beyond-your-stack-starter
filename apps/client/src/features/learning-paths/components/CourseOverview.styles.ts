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

export const StyledDescription = styled.p`
  margin: 0;
  line-height: 1.6;
`;

export const StyledFacts = styled.dl`
  display: grid;
  grid-template-columns: 1fr;
  gap: ${({ theme }) => theme.spacing.md};
  margin: 0;

  @media (min-width: 640px) {
    grid-template-columns: repeat(4, 1fr);
  }
`;

export const StyledFact = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
`;

export const StyledFactLabel = styled.dt`
  color: ${({ theme }) => theme.colors.mutedText};
  font-size: 14px;
`;

export const StyledFactValue = styled.dd`
  margin: 0;
  font-weight: 600;
  text-transform: capitalize;
`;
