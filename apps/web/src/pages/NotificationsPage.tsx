import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Bell, Check } from 'lucide-react';
import { apiClient } from '@/configuration/env';
import { Badge, Button, Card, EmptyState, Skeleton } from '@/components/ui';
import { formatRelativeTime } from '@/utils/format';

export default function NotificationsPage() {
  const qc = useQueryClient();
  const q = useQuery({
    queryKey: ['notifications'],
    queryFn: ({ signal }) => apiClient.listNotifications(false, { signal }).then((r) => r.data),
  });

  const markRead = useMutation({
    mutationFn: (id: string) => apiClient.markNotificationRead(id),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['notifications'] }),
  });

  const items = q.data ?? [];

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">Notifications &amp; Inbox</h1>
        <p className="mt-1 text-sm text-fg-muted">Persisted in-app alerts from the PostgreSQL workspace. Email digests and quiet hours land in Phase 7.</p>
      </div>

      {q.isLoading ? (
        <Skeleton className="h-48 w-full" />
      ) : items.length === 0 ? (
        <EmptyState icon={<Bell className="h-5 w-5" />} title="All caught up" description="No notifications are pending in your workspace." />
      ) : (
        <div className="space-y-2.5">
          {items.map((n) => (
            <Card key={n.id} className="flex flex-wrap items-start justify-between gap-3 p-4">
              <div className="min-w-0 flex-1">
                <div className="flex items-center gap-2">
                  <h2 className="text-sm font-semibold text-fg">{n.title}</h2>
                  {!n.isRead ? <Badge tone="primary">Unread</Badge> : <Badge tone="neutral">Read</Badge>}
                  <Badge tone="neutral">{n.kind}</Badge>
                </div>
                <p className="mt-1 text-sm text-fg-secondary">{n.body}</p>
                <p className="mt-1 text-xs text-fg-muted">{formatRelativeTime(n.createdAt)}</p>
              </div>
              {!n.isRead ? (
                <Button size="sm" variant="outline" loading={markRead.isPending} onClick={() => markRead.mutate(n.id)}>
                  <Check className="h-3.5 w-3.5" /> Mark read
                </Button>
              ) : null}
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
