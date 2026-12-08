import { useState } from 'react';
import {
  StyledHintButton,
  StyledHintList,
  StyledHintsHeader,
  StyledHintsPanel,
  StyledHintsTitle,
  StyledHintText,
} from './HintsPanel.styles';

export interface HintsPanelProps {
  hints: readonly string[];
}

/** Hints stay hidden until revealed one at a time or all at once. Text renders as plain text. */
export const HintsPanel = ({ hints }: HintsPanelProps) => {
  const [revealed, setRevealed] = useState<ReadonlySet<number>>(new Set());
  if (hints.length === 0) return null;
  const allShown = hints.every((_, i) => revealed.has(i));
  const reveal = (index: number) => setRevealed((prev) => new Set(prev).add(index));
  return (
    <StyledHintsPanel aria-labelledby="hints-title">
      <StyledHintsHeader>
        <StyledHintsTitle id="hints-title">Hints</StyledHintsTitle>
        <StyledHintButton
          type="button"
          disabled={allShown}
          onClick={() => setRevealed(new Set(hints.map((_, i) => i)))}
        >
          Show all hints
        </StyledHintButton>
      </StyledHintsHeader>
      <StyledHintList>
        {hints.map((hint, index) => {
          const open = revealed.has(index);
          const textId = `hint-text-${index}`;
          return (
            <li key={index}>
              <StyledHintButton
                type="button"
                aria-expanded={open}
                aria-controls={textId}
                onClick={() => reveal(index)}
              >
                {`Hint ${index + 1}`}
              </StyledHintButton>
              {open && <StyledHintText id={textId}>{hint}</StyledHintText>}
            </li>
          );
        })}
      </StyledHintList>
    </StyledHintsPanel>
  );
};
