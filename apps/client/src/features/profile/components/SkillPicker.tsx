import { useMemo, useState } from 'react';
import { Button } from '@/components/Button';
import { Modal } from '@/components/Modal';
import { TextField } from '@/components/TextField';
import { CheckIcon } from '@/layout/icons';
import { useAddSkills } from '../hooks/useAddSkills';
import { useAvailableSkills } from '../hooks/useAvailableSkills';
import type { AvailableSkill } from '../schemas/profileSchemas';
import { buildSections, categoryLabel, searchSkills } from '../skillCatalogue';
import type { SkillSection } from '../skillCatalogue';
import {
  StyledActions,
  StyledCheck,
  StyledError,
  StyledFooter,
  StyledGrid,
  StyledMessage,
  StyledOption,
  StyledOptionName,
  StyledOptionText,
  StyledOptionType,
  StyledPicker,
  StyledResults,
  StyledRetry,
  StyledSection,
  StyledSectionTitle,
  StyledSummary,
  StyledSummaryCount,
  StyledSummaryNames,
} from './SkillPicker.styles';

export interface SkillPickerProps {
  open: boolean;
  onClose: () => void;
  /** Called with a message to announce after skills were saved. */
  onSuccess: (message: string) => void;
}

const plural = (count: number): string => (count === 1 ? 'skill' : 'skills');

const joinNames = (skills: readonly AvailableSkill[]): string =>
  skills.map((skill) => skill.name).join(', ');

/** Mounts its content only while open, so search and selection reset on every open. */
export const SkillPicker = ({ open, ...rest }: SkillPickerProps) =>
  open ? <SkillPickerContent {...rest} /> : null;

const SkillPickerContent = ({ onClose, onSuccess }: Omit<SkillPickerProps, 'open'>) => {
  const [query, setQuery] = useState('');
  const [selected, setSelected] = useState<ReadonlySet<number>>(new Set());
  const available = useAvailableSkills();
  const add = useAddSkills();

  const skills = useMemo(() => available.data ?? [], [available.data]);
  const searching = query.trim() !== '';
  const sections = useMemo<SkillSection[]>(() => {
    if (!searching) return buildSections(skills);
    return [{ id: 'results', title: 'Results', skills: searchSkills(skills, query) }];
  }, [skills, query, searching]);
  const matchCount = sections.reduce((total, section) => total + section.skills.length, 0);

  // Derived from the catalogue so a skill that was saved (and so left it) drops out.
  const chosen = skills.filter((skill) => selected.has(skill.id));
  const failed = add.data?.failed ?? [];

  const toggle = (id: number) => {
    add.reset();
    setSelected((current) => {
      const next = new Set(current);
      if (!next.delete(id)) next.add(id);
      return next;
    });
  };

  const submit = () => {
    if (chosen.length === 0 || add.isPending) return;
    add.mutate(chosen, {
      onSuccess: ({ added, failed: rejected }) => {
        if (added.length > 0) {
          onSuccess(
            added.length === 1
              ? `${added[0].name} added to your profile.`
              : `${added.length} skills added to your profile.`,
          );
        }
        if (rejected.length === 0) {
          onClose();
          return;
        }
        setSelected(new Set(rejected.map(({ skill }) => skill.id)));
      },
    });
  };

  const footer = (
    <StyledFooter>
      <StyledSummary aria-live="polite">
        <StyledSummaryCount>
          {chosen.length} {plural(chosen.length)} selected
        </StyledSummaryCount>
        {chosen.length > 0 ? <StyledSummaryNames>{joinNames(chosen)}</StyledSummaryNames> : null}
      </StyledSummary>
      <StyledActions>
        {chosen.length > 0 && !add.isPending ? (
          <Button variant="ghost" onClick={() => setSelected(new Set())}>
            Clear
          </Button>
        ) : null}
        <Button onClick={onClose}>Cancel</Button>
        <Button variant="primary" onClick={submit} disabled={chosen.length === 0 || add.isPending}>
          {add.isPending ? 'Adding…' : 'Add Skills'}
        </Button>
      </StyledActions>
    </StyledFooter>
  );

  return (
    <Modal
      open
      size="lg"
      title="Add Skills"
      description="Search and select the skills you want to add to your profile."
      onClose={onClose}
      footer={footer}
    >
      <StyledPicker>
        <TextField
          label="Search skills"
          type="search"
          placeholder="Search by name"
          autoComplete="off"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
        />
        {available.isPending ? <StyledMessage role="status">Loading skills…</StyledMessage> : null}
        {available.isError ? (
          <StyledRetry>
            <StyledError role="alert">
              {available.error.message || 'Could not load skills.'}
            </StyledError>
            <Button onClick={() => void available.refetch()}>Retry</Button>
          </StyledRetry>
        ) : null}
        {available.isSuccess && skills.length === 0 ? (
          <StyledMessage>There are no more skills to add.</StyledMessage>
        ) : null}
        {available.isSuccess && skills.length > 0 ? (
          <>
            <StyledMessage role="status">
              {searching ? `${matchCount} ${plural(matchCount)} found` : ''}
            </StyledMessage>
            <StyledResults>
              {searching && matchCount === 0 ? (
                <StyledMessage>No skills match “{query.trim()}”.</StyledMessage>
              ) : (
                sections.map((section) => (
                  <StyledSection key={section.id} aria-labelledby={`picker-${section.id}`}>
                    <StyledSectionTitle id={`picker-${section.id}`}>
                      {section.title}
                    </StyledSectionTitle>
                    <StyledGrid>
                      {section.skills.map((skill) => {
                        const isSelected = selected.has(skill.id);
                        return (
                          <li key={skill.id}>
                            <StyledOption
                              type="button"
                              aria-pressed={isSelected}
                              $selected={isSelected}
                              onClick={() => toggle(skill.id)}
                            >
                              <StyledOptionText>
                                <StyledOptionName>{skill.name}</StyledOptionName>
                                <StyledOptionType>{categoryLabel(skill.type)}</StyledOptionType>
                              </StyledOptionText>
                              {isSelected ? (
                                <StyledCheck>
                                  <CheckIcon />
                                </StyledCheck>
                              ) : null}
                            </StyledOption>
                          </li>
                        );
                      })}
                    </StyledGrid>
                  </StyledSection>
                ))
              )}
            </StyledResults>
          </>
        ) : null}
        {failed.length > 0 ? (
          <StyledError role="alert">
            Could not add {joinNames(failed.map(({ skill }) => skill))}. {failed[0].message}
          </StyledError>
        ) : null}
        {add.isError ? <StyledError role="alert">{add.error.message}</StyledError> : null}
      </StyledPicker>
    </Modal>
  );
};
