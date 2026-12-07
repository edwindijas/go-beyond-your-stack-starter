import { StyledGlyph, StyledIllustration } from './SkillIllustration.styles';
import { illustrationFor } from './skillIllustrationKind';

export interface SkillIllustrationProps {
  name: string;
  type: string;
  size?: number;
}

export const SkillIllustration = ({ name, type, size = 64 }: SkillIllustrationProps) => {
  const art = illustrationFor(name, type);
  return (
    <StyledIllustration $size={size} data-kind={art.kind} aria-hidden="true">
      {art.kind === 'monogram' && art.text}
      {art.kind === 'react' && (
        <StyledGlyph viewBox="0 0 24 24" focusable="false">
          <circle cx="12" cy="12" r="1.6" />
          <ellipse cx="12" cy="12" rx="10" ry="4" />
          <ellipse cx="12" cy="12" rx="10" ry="4" transform="rotate(60 12 12)" />
          <ellipse cx="12" cy="12" rx="10" ry="4" transform="rotate(120 12 12)" />
        </StyledGlyph>
      )}
      {art.kind === 'database' && (
        <StyledGlyph viewBox="0 0 24 24" focusable="false">
          <ellipse cx="12" cy="5" rx="8" ry="3" />
          <path d="M4 5v14c0 1.7 3.6 3 8 3s8-1.3 8-3V5" />
          <path d="M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3" />
        </StyledGlyph>
      )}
      {art.kind === 'code' && (
        <StyledGlyph viewBox="0 0 24 24" focusable="false">
          <path d="M8 7l-5 5 5 5" />
          <path d="M16 7l5 5-5 5" />
          <path d="M14 4l-4 16" />
        </StyledGlyph>
      )}
    </StyledIllustration>
  );
};
