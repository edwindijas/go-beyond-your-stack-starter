import styled from 'styled-components';

/** Shared size and stroke style for every icon. Color follows the parent text color. */
export const iconSize = 20;

export const StyledIcon = styled.svg`
  width: ${iconSize}px;
  height: ${iconSize}px;
  flex-shrink: 0;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.75;
  stroke-linecap: round;
  stroke-linejoin: round;
`;
