import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/configuration/env';
import { Card, Skeleton } from '@/components/ui';
import { formatRelativeTime } from '@/utils/format';

export default function ActivityPage() {
  const q = useQuery({
    queryKey: ['dashboard', 'activity', 'full'],
    queryFn: ({ signal }) => apiClient.getDashboardActivity(50, { signal }).then((r) => r.data),
  });

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">Recent Activity</h1>
        <p className="mt-1 text-sm text-fg-muted">Chronological audit trail of workspace actions stored in PostgreSQL `activity_logs`.</p>
      </div>
      <Card className="divide-y divide-border">
        {q.isLoading ? (
          <div className="p-5"><Skeleton className="h-32 w-full" /></div>
        ) : (q.data ?? []).map((a) => (
          <div key={a.id} className="flex flex-wrap items-center justify-between gap-2 px-5 py-3 text-sm">
            <div>
              <p className="font-medium text-fg">{a.summary}</p>
              <p className="text-xs text-fg-muted">{a.actorName} · {a.action}</p>
            </div>
            <span className="text-xs text-fg-muted tabular-nums">{formatRelativeTime(a.createdAt)}</span>
          </div>
        ))}
      </Card>
    </div>
  );
}
