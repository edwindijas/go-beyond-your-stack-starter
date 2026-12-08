import type { ComponentPropsWithoutRef } from 'react';
import { StyledButton } from './Button.styles';
import type { ButtonVariant } from './Button.styles';

export interface ButtonProps extends ComponentPropsWithoutRef<'button'> {
  variant?: ButtonVariant;
}

/** Text button. Defaults to `type="button"` so it never submits a form by accident. */
export const Button = ({ variant = 'secondary', type = 'button', ...rest }: ButtonProps) => (
  <StyledButton $variant={variant} type={type} {...rest} />
);
