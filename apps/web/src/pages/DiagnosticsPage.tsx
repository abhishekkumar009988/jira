import { useQuery } from '@tanstack/react-query';
import { Activity, Database, RefreshCw, Server, Wifi } from 'lucide-react';
import { apiClient } from '@/configuration/env';
import { useRealtime } from '@/providers/RealtimeProvider';
import { Badge, Button, Card, Skeleton } from '@/components/ui';
import { formatRelativeTime } from '@/utils/format';

export default function DiagnosticsPage() {
  const { status: wsStatus, lastEvent } = useRealtime();
  const healthQ = useQuery({
    queryKey: ['health', 'ready'],
    queryFn: ({ signal }) => apiClient.getHealth('ready', { signal }),
    refetchInterval: 15_000,
  });
  const outboxQ = useQuery({
    queryKey: ['admin', 'outbox'],
    queryFn: ({ signal }) => apiClient.getOutboxStatus({ signal }).then((r) => r.data),
    refetchInterval: 15_000,
  });

  const h = healthQ.data;
  const ob = outboxQ.data;
  const checks = h?.checks ?? {};

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">System Diagnostics</h1>
          <p className="mt-1 text-sm text-fg-muted">
            Live readiness probes for the Go API, PostgreSQL 17, Redis cache, AI service policy, and WebSocket hub.
          </p>
        </div>
        <Button variant="outline" size="sm" onClick={() => void healthQ.refetch()}>
          <RefreshCw className="h-3.5 w-3.5" /> Refresh probes
        </Button>
      </div>

      {healthQ.isLoading ? (
        <Skeleton className="h-40 w-full" />
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <Card className="p-4">
            <div className="flex items-center justify-between">
              <span className="text-xs font-medium text-fg-muted">API Service</span>
              <Server className="h-4 w-4 text-primary" />
            </div>
            <div className="mt-2 flex items-center gap-2">
              <Badge tone={h?.status === 'ok' ? 'success' : h?.status === 'degraded' ? 'warning' : 'critical'}>
                {(h?.status ?? 'unavailable').toUpperCase()}
              </Badge>
              <span className="font-mono text-xs text-fg-muted">v{h?.version ?? '—'}</span>
            </div>
            <p className="mt-1 text-xs text-fg-muted">Env: {h?.environment ?? 'unknown'}</p>
          </Card>

          <Card className="p-4">
            <div className="flex items-center justify-between">
              <span className="text-xs font-medium text-fg-muted">PostgreSQL 17</span>
              <Database className="h-4 w-4 text-success" />
            </div>
            <div className="mt-2 flex items-center gap-2">
              <Badge tone={checks.postgres?.status === 'ok' ? 'success' : 'critical'}>
                {(checks.postgres?.status ?? 'unknown').toUpperCase()}
              </Badge>
              {checks.postgres?.latencyMs !== undefined ? (
                <span className="font-mono text-xs tabular-nums text-fg-muted">{checks.postgres.latencyMs.toFixed(1)} ms</span>
              ) : null}
            </div>
          </Card>

          <Card className="p-4">
            <div className="flex items-center justify-between">
              <span className="text-xs font-medium text-fg-muted">Redis Cache</span>
              <Activity className="h-4 w-4 text-info" />
            </div>
            <div className="mt-2">
              <Badge tone={checks.redis?.status === 'ok' ? 'success' : 'warning'}>
                {(checks.redis?.status ?? 'disabled').toUpperCase()}
              </Badge>
            </div>
            <p className="mt-1 text-xs text-fg-muted">Graceful fallback active when unreachable.</p>
          </Card>

          <Card className="p-4">
            <div className="flex items-center justify-between">
              <span className="text-xs font-medium text-fg-muted">WebSocket Hub</span>
              <Wifi className="h-4 w-4 text-primary" />
            </div>
            <div className="mt-2">
              <Badge tone={wsStatus === 'connected' ? 'success' : 'warning'}>{wsStatus.toUpperCase()}</Badge>
            </div>
            <p className="mt-1 text-xs text-fg-muted">
              Last event: {lastEvent ? `${lastEvent.type} (${formatRelativeTime(lastEvent.timestamp)})` : 'none'}
            </p>
          </Card>
        </div>
      )}

      <Card className="p-5 text-sm">
        <h2 className="text-base font-semibold text-fg">Transactional Outbox &amp; Worker Status</h2>
        <p className="mt-1 text-xs text-fg-muted">
          Live metrics from <code className="rounded bg-surface-secondary px-1 py-0.5 font-mono text-[11px]">outbox_events</code> and <code className="rounded bg-surface-secondary px-1 py-0.5 font-mono text-[11px]">processed_events</code>.
        </p>
        <div className="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-5 text-xs">
          <div className="rounded-md bg-surface-secondary p-3">
            <span className="text-fg-muted">Pending</span>
            <p className="mt-1 text-lg font-semibold tabular-nums text-fg">{ob?.pendingCount ?? 0}</p>
          </div>
          <div className="rounded-md bg-surface-secondary p-3">
            <span className="text-fg-muted">Processing</span>
            <p className="mt-1 text-lg font-semibold tabular-nums text-fg">{ob?.processingCount ?? 0}</p>
          </div>
          <div className="rounded-md bg-surface-secondary p-3">
            <span className="text-fg-muted">Published</span>
            <p className="mt-1 text-lg font-semibold tabular-nums text-success">{ob?.publishedCount ?? 0}</p>
          </div>
          <div className="rounded-md bg-surface-secondary p-3">
            <span className="text-fg-muted">Failed / Dead-Letter</span>
            <p className="mt-1 text-lg font-semibold tabular-nums text-critical">{ob?.failedCount ?? 0}</p>
          </div>
          <div className="rounded-md bg-surface-secondary p-3">
            <span className="text-fg-muted">Deduplicated Total</span>
            <p className="mt-1 text-lg font-semibold tabular-nums text-fg">{ob?.processedEvents ?? 0}</p>
          </div>
        </div>
      </Card>

      <Card className="p-5 text-sm">
        <h2 className="text-base font-semibold text-fg">AI Provider Safety Status</h2>
        <p className="mt-1 text-xs text-fg-muted">
          Configured provider: <strong className="font-mono text-fg">{checks.ai?.status ?? 'disabled'}</strong>.
          Sensitive customer identity documents (Aadhaar, PAN, insurance files) are blocked from external transmission by local-only policy.
        </p>
      </Card>
    </div>
  );
}
