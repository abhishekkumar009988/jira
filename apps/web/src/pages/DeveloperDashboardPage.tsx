import { useQuery } from '@tanstack/react-query';
import { Bug, Code2, GitBranch, Lock, PlayCircle } from 'lucide-react';
import { apiClient } from '@/configuration/env';
import { useMe } from '@/hooks/useWorkspace';
import { useUIStore } from '@/stores/uiStore';
import { Badge, Button, Card, Skeleton } from '@/components/ui';
import { BlockedBadge, PriorityBadge, WorkTypeIcon } from '@/components/app/StatusBadges';
import { formatDate } from '@/utils/format';

export default function DeveloperDashboardPage() {
  const { data: me } = useMe();
  const { setSelectedWorkItemId, setQuickCreateOpen } = useUIStore();

  const { data: res, isLoading } = useQuery({
    queryKey: ['work-items', 'dev-dashboard'],
    queryFn: ({ signal }) => apiClient.listWorkItems({ pageSize: 50 }, { signal }),
  });

  const items = res?.data ?? [];
  const criticalOrHigh = items.filter((i) => i.statusCategory !== 'done' && (i.priority === 'critical' || i.priority === 'high'));
  const bugs = items.filter((i) => i.workTypeKey === 'bug' && i.statusCategory !== 'done');
  const blocked = items.filter((i) => i.isBlocked && i.statusCategory !== 'done');

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">Developer Workspace</h1>
          <p className="mt-1 text-sm text-fg-muted">
            Prioritized tasks, bugs, and blockers for {me?.user.displayName ?? 'Developer'}. GitHub/VS Code actions remain disabled until connected.
          </p>
        </div>
        <Button size="sm" onClick={() => setQuickCreateOpen(true)}>Create Bug / Task</Button>
      </div>

      {/* Summary strip */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card className="p-4">
          <p className="text-xs text-fg-muted">Active Priorities</p>
          <p className="mt-1 text-2xl font-semibold tabular-nums">{criticalOrHigh.length}</p>
        </Card>
        <Card className="p-4">
          <p className="text-xs text-fg-muted">Open Bugs</p>
          <p className="mt-1 text-2xl font-semibold tabular-nums text-critical">{bugs.length}</p>
        </Card>
        <Card className="p-4">
          <p className="text-xs text-fg-muted">Blocked Items</p>
          <p className="mt-1 text-2xl font-semibold tabular-nums text-warning">{blocked.length}</p>
        </Card>
        <Card className="p-4">
          <p className="text-xs text-fg-muted">Total Tracked Tasks</p>
          <p className="mt-1 text-2xl font-semibold tabular-nums">{items.length}</p>
        </Card>
      </div>

      {/* Disabled future integrations */}
      <Card className="p-4">
        <div className="mb-2 flex items-center gap-2 text-xs font-semibold text-fg-secondary">
          <Lock className="h-3.5 w-3.5" />
          Future Developer Integrations (Disabled until Phases 5 / 8 / 9)
        </div>
        <div className="flex flex-wrap gap-2">
          {[
            { label: 'Create Git Branch', reason: 'Connect GitHub App in Phase 5' },
            { label: 'Open in VS Code', reason: 'VS Code extension planned in Phase 8' },
            { label: 'AI Explain Error', reason: 'AI provider disabled by default (Phase 9)' },
            { label: 'View Failed CI Tests', reason: 'GitHub Actions webhook planned in Phase 5' },
            { label: 'Create Pull Request', reason: 'GitHub App planned in Phase 5' },
          ].map((action) => (
            <Button key={action.label} size="sm" variant="outline" disabled title={action.reason}>
              <GitBranch className="h-3.5 w-3.5" />
              {action.label}
            </Button>
          ))}
        </div>
      </Card>

      {/* Work queue */}
      <Card className="overflow-hidden">
        <div className="flex items-center justify-between border-b border-border px-5 py-3.5">
          <h2 className="flex items-center gap-2 text-base font-semibold text-fg">
            <Code2 className="h-4 w-4 text-primary" />
            Active Engineering Queue
          </h2>
          <Badge tone="success">Live DB</Badge>
        </div>
        {isLoading ? (
          <div className="space-y-2 p-5">
            {Array.from({ length: 5 }).map((_, i) => <Skeleton key={i} className="h-12 w-full" />)}
          </div>
        ) : (
          <div className="scroll-thin overflow-x-auto">
            <table className="w-full min-w-[760px] text-left text-sm">
              <thead className="border-b border-border bg-surface-secondary/60 text-xs font-semibold text-fg-secondary">
                <tr>
                  <th className="px-4 py-2.5">Key</th>
                  <th className="px-4 py-2.5">Summary</th>
                  <th className="px-4 py-2.5">Project</th>
                  <th className="px-4 py-2.5">Status</th>
                  <th className="px-4 py-2.5">Priority</th>
                  <th className="px-4 py-2.5">Due</th>
                  <th className="px-4 py-2.5">Points</th>
                  <th className="px-4 py-2.5 text-right">Action</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {items.filter((i) => i.statusCategory !== 'done').map((it) => (
                  <tr key={it.id} className="hover:bg-surface-hover/50">
                    <td className="px-4 py-2.5 whitespace-nowrap">
                      <span className="inline-flex items-center gap-1.5 font-mono text-xs font-semibold text-primary">
                        <WorkTypeIcon typeKey={it.workTypeKey} className="h-3.5 w-3.5" />
                        {it.key}
                      </span>
                    </td>
                    <td className="px-4 py-2.5">
                      <button
                        type="button"
                        onClick={() => setSelectedWorkItemId(it.id)}
                        className="text-left font-medium text-fg hover:text-primary"
                      >
                        {it.summary}
                      </button>
                      {it.isBlocked ? <span className="ml-2 inline-flex"><BlockedBadge reason={it.blockedReason} /></span> : null}
                    </td>
                    <td className="px-4 py-2.5 text-fg-secondary">{it.projectKey}</td>
                    <td className="px-4 py-2.5"><Badge tone="neutral">{it.statusName}</Badge></td>
                    <td className="px-4 py-2.5"><PriorityBadge priority={it.priority} /></td>
                    <td className="px-4 py-2.5 tabular-nums text-fg-secondary">{formatDate(it.dueDate)}</td>
                    <td className="px-4 py-2.5 tabular-nums text-fg-secondary">{it.storyPoints ?? '—'}</td>
                    <td className="px-4 py-2.5 text-right">
                      <Button size="sm" variant="ghost" onClick={() => setSelectedWorkItemId(it.id)}>
                        <PlayCircle className="h-3.5 w-3.5" /> Open
                      </Button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      {bugs.length > 0 ? (
        <Card className="p-4">
          <h3 className="mb-2 flex items-center gap-1.5 text-sm font-semibold text-fg">
            <Bug className="h-4 w-4 text-critical" />
            High-Attention Pilot Bugs
          </h3>
          <div className="grid gap-2 md:grid-cols-2 lg:grid-cols-3">
            {bugs.slice(0, 6).map((b) => (
              <button
                key={b.id}
                type="button"
                onClick={() => setSelectedWorkItemId(b.id)}
                className="rounded-md border border-border p-3 text-left transition-colors hover:border-primary/50 hover:bg-surface-hover/50"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="font-mono text-xs font-semibold text-critical">{b.key}</span>
                  <PriorityBadge priority={b.priority} />
                </div>
                <p className="mt-1 line-clamp-2 text-xs font-medium text-fg">{b.summary}</p>
              </button>
            ))}
          </div>
        </Card>
      ) : null}
    </div>
  );
}
