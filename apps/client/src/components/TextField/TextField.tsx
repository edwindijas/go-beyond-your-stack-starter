import { useId } from 'react';
import type { ComponentPropsWithoutRef, ReactNode } from 'react';
import {
  StyledAdornment,
  StyledControl,
  StyledError,
  StyledField,
  StyledHint,
  StyledInput,
  StyledLabel,
} from './TextField.styles';

export interface TextFieldProps extends Omit<ComponentPropsWithoutRef<'input'>, 'id'> {
  label: string;
  /** Validation message. Marks the input invalid and is announced to assistive technology. */
  error?: string;
  /** Helper text shown below the input while there is no error. */
  hint?: string;
  /** Control shown inside the input's right edge, for example a show/hide button. */
  endAdornment?: ReactNode;
}

/** Labelled text input with an optional hint, error message and trailing control. */
export const TextField = ({ label, error, hint, endAdornment, ...inputProps }: TextFieldProps) => {
  const id = useId();
  const messageId = `${id}-message`;
  const hasMessage = Boolean(error) || Boolean(hint);
  return (
    <StyledField>
      <StyledLabel htmlFor={id}>{label}</StyledLabel>
      <StyledControl $invalid={Boolean(error)}>
        <StyledInput
          {...inputProps}
          id={id}
          aria-invalid={error ? true : undefined}
          aria-describedby={hasMessage ? messageId : undefined}
        />
        {endAdornment ? <StyledAdornment>{endAdornment}</StyledAdornment> : null}
      </StyledControl>
      {error ? (
        <StyledError id={messageId}>{error}</StyledError>
      ) : hint ? (
        <StyledHint id={messageId}>{hint}</StyledHint>
      ) : null}
    </StyledField>
  );
};
