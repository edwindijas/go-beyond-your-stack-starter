import styled from 'styled-components';

export const StyledTrack = styled.div`
  height: 8px;
  overflow: hidden;
  background: ${({ theme }) => theme.colors.border};
  border-radius: 999px;
`;

export const StyledFill = styled.div<{ $percent: number }>`
  width: ${({ $percent }) => $percent}%;
  height: 100%;
  background: ${({ theme }) => theme.colors.inverse};
  border-radius: 999px;
  transition: width 0.4s ease;

  @media (prefers-reduced-motion: reduce) {
    transition: none;
  }
`;
