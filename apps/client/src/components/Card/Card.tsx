import type { ComponentPropsWithoutRef } from 'react';
import { StyledCard } from './Card.styles';

export type CardProps = ComponentPropsWithoutRef<'div'>;

/** Bordered surface that groups related content. */
export const Card = (props: CardProps) => <StyledCard {...props} />;
