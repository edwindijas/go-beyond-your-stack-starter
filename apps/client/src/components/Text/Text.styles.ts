import styled, { css } from 'styled-components';

export type TextVariant = 'heading' | 'body' | 'muted';

type StyledTextProps = {
  $variant: TextVariant;
};

const variants = {
  heading: css`
    font-size: 24px;
    font-weight: 600;
    color: ${({ theme }) => theme.colors.text};
  `,
  body: css`
    font-size: 16px;
    color: ${({ theme }) => theme.colors.text};
  `,
  muted: css`
    font-size: 14px;
    color: ${({ theme }) => theme.colors.mutedText};
  `,
};

export const StyledText = styled.p<StyledTextProps>`
  margin: 0;
  ${({ $variant }) => variants[$variant]}
`;
