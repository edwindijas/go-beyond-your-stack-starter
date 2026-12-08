import { useId } from 'react';
import { languageLabel } from '../utils/languageLabels';
import { StyledLabel, StyledSelect, StyledWrapper } from './LanguageSelector.styles';

export interface LanguageSelectorProps {
  /** Language ids to offer, in display order. */
  languages: readonly string[];
  value: string;
  onChange: (language: string) => void;
  disabled?: boolean;
  label?: string;
}

export const LanguageSelector = ({
  languages,
  value,
  onChange,
  disabled = false,
  label = 'Language',
}: LanguageSelectorProps) => {
  const id = useId();
  return (
    <StyledWrapper>
      <StyledLabel htmlFor={id}>{label}</StyledLabel>
      <StyledSelect
        id={id}
        value={value}
        disabled={disabled}
        onChange={(event) => onChange(event.target.value)}
      >
        {languages.map((language) => (
          <option key={language} value={language}>
            {languageLabel(language)}
          </option>
        ))}
      </StyledSelect>
    </StyledWrapper>
  );
};
