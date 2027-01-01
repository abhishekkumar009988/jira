import { forwardRef } from 'react';
import type { InputHTMLAttributes, LabelHTMLAttributes, SelectHTMLAttributes, TextareaHTMLAttributes } from 'react';
import { cn } from '@projectos/ui';

export const Label = forwardRef<HTMLLabelElement, LabelHTMLAttributes<HTMLLabelElement>>(
  ({ className, ...props }, ref) => (
    <label ref={ref} className={cn('block text-[13px] font-medium text-fg mb-1.5', className)} {...props} />
  ),
);
Label.displayName = 'Label';

export interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  error?: string;
}

export const Input = forwardRef<HTMLInputElement, InputProps>(({ className, error, ...props }, ref) => (
  <input
    ref={ref}
    aria-invalid={Boolean(error) || undefined}
    className={cn(
      'h-10 w-full rounded-md border bg-[var(--bg-input)] px-3 text-sm text-fg placeholder:text-fg-muted transition-colors disabled:opacity-60 disabled:cursor-not-allowed',
      error ? 'border-critical focus-visible:outline-critical' : 'border-border-input hover:border-border-strong',
      className,
    )}
    {...props}
  />
));
Input.displayName = 'Input';

export interface TextareaProps extends TextareaHTMLAttributes<HTMLTextAreaElement> {
  error?: string;
}

export const Textarea = forwardRef<HTMLTextAreaElement, TextareaProps>(({ className, error, ...props }, ref) => (
  <textarea
    ref={ref}
    aria-invalid={Boolean(error) || undefined}
    className={cn(
      'min-h-[88px] w-full rounded-md border bg-[var(--bg-input)] px-3 py-2 text-sm text-fg placeholder:text-fg-muted transition-colors disabled:opacity-60',
      error ? 'border-critical focus-visible:outline-critical' : 'border-border-input hover:border-border-strong',
      className,
    )}
    {...props}
  />
));
Textarea.displayName = 'Textarea';

export interface SelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
  error?: string;
}

export const Select = forwardRef<HTMLSelectElement, SelectProps>(({ className, error, children, ...props }, ref) => (
  <select
    ref={ref}
    aria-invalid={Boolean(error) || undefined}
    className={cn(
      'h-10 w-full rounded-md border bg-[var(--bg-input)] px-3 text-sm text-fg transition-colors disabled:opacity-60',
      error ? 'border-critical focus-visible:outline-critical' : 'border-border-input hover:border-border-strong',
      className,
    )}
    {...props}
  >
    {children}
  </select>
));
Select.displayName = 'Select';

export function FieldError({ message }: { message?: string }) {
  if (!message) return null;
  return (
    <p role="alert" className="mt-1 text-xs font-medium text-critical">
      {message}
    </p>
  );
}

export function Switch({
  checked,
  onChange,
  label,
  disabled,
}: {
  checked: boolean;
  onChange: (next: boolean) => void;
  label: string;
  disabled?: boolean;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      disabled={disabled}
      onClick={() => onChange(!checked)}
      className={cn(
        'relative inline-flex h-6 w-11 shrink-0 items-center rounded-full border transition-colors disabled:opacity-50',
        checked ? 'bg-primary border-transparent' : 'bg-surface-secondary border-border-strong',
      )}
    >
      <span
        className={cn(
          'inline-block h-4 w-4 transform rounded-full bg-white shadow transition-transform',
          checked ? 'translate-x-6' : 'translate-x-1',
        )}
      />
    </button>
  );
}
