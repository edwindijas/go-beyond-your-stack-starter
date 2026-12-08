import { useState } from 'react';
import { TextField } from '@/components/TextField';
import type { TextFieldProps } from '@/components/TextField';
import { EyeIcon, EyeOffIcon } from '@/layout/icons';
import { StyledToggle } from './PasswordField.styles';

export type PasswordFieldProps = Omit<TextFieldProps, 'type' | 'endAdornment'>;

/** Password input with a button that shows or hides the typed text. */
export const PasswordField = (props: PasswordFieldProps) => {
  const [visible, setVisible] = useState(false);
  return (
    <TextField
      {...props}
      type={visible ? 'text' : 'password'}
      endAdornment={
        <StyledToggle
          type="button"
          aria-label={`${visible ? 'Hide' : 'Show'} ${props.label.toLowerCase()}`}
          aria-pressed={visible}
          onClick={() => setVisible((current) => !current)}
        >
          {visible ? <EyeOffIcon /> : <EyeIcon />}
        </StyledToggle>
      }
    />
  );
};
