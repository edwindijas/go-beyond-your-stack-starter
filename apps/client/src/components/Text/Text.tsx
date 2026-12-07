import type { ComponentPropsWithoutRef } from 'react';
import { StyledText } from './Text.styles';
import type { TextVariant } from './Text.styles';

export type { TextVariant };

export type TextProps = ComponentPropsWithoutRef<'p'> & {
  variant?: TextVariant;
  /** Element to render, for example `h1`. Defaults to `p`. */
  as?: 'p' | 'span' | 'h1' | 'h2' | 'h3';
};

/** Typography primitive. */
export const Text = ({ variant = 'body', ...rest }: TextProps) => (
  <StyledText $variant={variant} {...rest} />
);
