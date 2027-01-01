import type { HTMLAttributes, ReactNode } from 'react';
import { AlertTriangle, CheckCircle2, Info, XCircle } from 'lucide-react';
import { cn } from '@projectos/ui';

export type BadgeTone = 'neutral' | 'primary' | 'success' | 'warning' | 'critical' | 'info';

const badgeTones: Record<BadgeTone, string> = {
  neutral: 'bg-surface-secondary text-fg-secondary border-border',
  primary: 'bg-primary-soft text-primary-soft-fg border-primary/25',
  success: 'bg-success-soft text-success-fg border-success/25',
  warning: 'bg-warning-soft text-warning-fg border-warning/25',
  critical: 'bg-critical-soft text-critical-fg border-critical/25',
  info: 'bg-info-soft text-info-fg border-info/25',
};

export function Badge({
  tone = 'neutral',
  className,
  children,
}: {
  tone?: BadgeTone;
  className?: string;
  children: ReactNode;
}) {
  return (
    <span
      className={cn(
        'inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs font-medium leading-4 whitespace-nowrap',
        badgeTones[tone],
        className,
      )}
    >
      {children}
    </span>
  );
}

export function Card({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return (
    <div
      className={cn('rounded-lg border border-border bg-surface shadow-sm', className)}
      {...props}
    />
  );
}

export function Alert({
  tone = 'info',
  title,
  children,
  className,
}: {
  tone?: 'info' | 'success' | 'warning' | 'critical';
  title?: string;
  children: ReactNode;
  className?: string;
}) {
  const Icon =
    tone === 'success'
      ? CheckCircle2
      : tone === 'warning'
        ? AlertTriangle
        : tone === 'critical'
          ? XCircle
          : Info;
  return (
    <div
      role={tone === 'critical' ? 'alert' : 'status'}
      className={cn(
        'flex items-start gap-3 rounded-lg border p-3 text-sm',
        tone === 'info' && 'border-info/30 bg-info-soft text-info-fg',
        tone === 'success' && 'border-success/30 bg-success-soft text-success-fg',
        tone === 'warning' && 'border-warning/30 bg-warning-soft text-warning-fg',
        tone === 'critical' && 'border-critical/30 bg-critical-soft text-critical-fg',
        className,
      )}
    >
      <Icon className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
      <div className="min-w-0 flex-1">
        {title ? <p className="font-semibold">{title}</p> : null}
        <div className={cn(title ? 'mt-0.5 text-[13px]' : '')}>{children}</div>
      </div>
    </div>
  );
}

export function Avatar({ name, size = 'md' }: { name: string | null | undefined; size?: 'sm' | 'md' | 'lg' }) {
  const text = (name || '?')
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase() ?? '')
    .join('');
  return (
    <span
      title={name || 'Unassigned'}
      aria-label={name || 'Unassigned'}
      className={cn(
        'inline-flex shrink-0 items-center justify-center rounded-full border border-border bg-primary-soft font-semibold text-primary-soft-fg select-none',
        size === 'sm' && 'h-6 w-6 text-[10px]',
        size === 'md' && 'h-8 w-8 text-xs',
        size === 'lg' && 'h-10 w-10 text-sm',
      )}
    >
      {text}
    </span>
  );
}

export function ProgressBar({ value, max = 100, label, tone = 'primary' }: { value: number; max?: number; label?: string; tone?: 'primary' | 'success' | 'warning' | 'critical' }) {
  const pct = Math.max(0, Math.min(100, max > 0 ? (value / max) * 100 : 0));
  return (
    <div className="w-full" role="progressbar" aria-valuenow={Math.round(pct)} aria-valuemin={0} aria-valuemax={100} aria-label={label}>
      <div className="h-2 w-full overflow-hidden rounded-full bg-surface-secondary">
        <div
          className={cn(
            'h-full rounded-full transition-all',
            tone === 'primary' && 'bg-primary',
            tone === 'success' && 'bg-success',
            tone === 'warning' && 'bg-warning',
            tone === 'critical' && 'bg-critical',
          )}
          style={{ width: `${pct}%` }}
        />
      </div>
    </div>
  );
}

export function Skeleton({ className }: { className?: string }) {
  return <div className={cn('animate-pulse rounded-md bg-surface-secondary', className)} aria-hidden="true" />;
}

export function Separator({ className }: { className?: string }) {
  return <hr className={cn('border-0 border-t border-border', className)} />;
}

export function EmptyState({
  icon,
  title,
  description,
  action,
}: {
  icon?: ReactNode;
  title: string;
  description: string;
  action?: ReactNode;
}) {
  return (
    <div className="flex flex-col items-center justify-center rounded-lg border border-dashed border-border-strong bg-surface p-10 text-center">
      {icon ? <div className="mb-3 rounded-full bg-surface-secondary p-3 text-fg-muted">{icon}</div> : null}
      <h3 className="text-base font-semibold text-fg">{title}</h3>
      <p className="mt-1 max-w-md text-sm text-fg-muted">{description}</p>
      {action ? <div className="mt-4">{action}</div> : null}
    </div>
  );
}

export function ErrorState({
  title = 'Unable to load data',
  message,
  onRetry,
}: {
  title?: string;
  message: string;
  onRetry?: () => void;
}) {
  return (
    <Alert tone="critical" title={title}>
      <p>{message}</p>
      {onRetry ? (
        <button
          type="button"
          onClick={onRetry}
          className="mt-2 inline-flex items-center rounded border border-critical/40 px-2.5 py-1 text-xs font-medium hover:bg-critical/10"
        >
          Retry request
        </button>
      ) : null}
    </Alert>
  );
}
