import styled from 'styled-components';

export const StyledWeek = styled.ul`
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: ${({ theme }) => theme.spacing.sm};
  margin: 0;
  padding: 0;
  list-style: none;
`;

export const StyledDay = styled.li`
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: ${({ theme }) => theme.spacing.xs};
  font-size: 12px;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledDayMark = styled.span<{ $active: boolean; $today: boolean }>`
  width: 100%;
  max-width: 36px;
  aspect-ratio: 1;
  display: grid;
  place-items: center;
  font-weight: 700;
  color: ${({ theme }) => theme.colors.background};
  background: ${({ theme, $active }) => ($active ? theme.colors.inverse : theme.colors.border)};
  border: 2px solid ${({ theme, $today }) => ($today ? theme.colors.inverse : 'transparent')};
  border-radius: 50%;
`;
