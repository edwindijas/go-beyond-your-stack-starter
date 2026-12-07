import { Text } from '@/components/Text';

export function NotFoundPage() {
  return (
    <>
      <Text variant="heading" as="h1">
        Page not found
      </Text>
      <Text variant="muted">The page you are looking for does not exist.</Text>
    </>
  );
}
