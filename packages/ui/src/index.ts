/**
 * @projectos/ui — shared UI utility contracts and class-name composer.
 * Full React component primitives live in apps/web/src/components/ui
 * and are kept aligned to @projectos/design-tokens.
 */
export function cn(...inputs: Array<string | false | null | undefined>): string {
  return inputs.filter(Boolean).join(' ');
}

export const componentStates = [
  'default',
  'hover',
  'focus',
  'active',
  'selected',
  'disabled',
  'loading',
  'empty',
  'error',
  'success',
  'read-only',
  'offline',
] as const;

export type ComponentState = (typeof componentStates)[number];

export const designSystemVersion = '0.2.0';
