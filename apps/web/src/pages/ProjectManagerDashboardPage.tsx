import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { apiClient } from '@/configuration/env';
import { Badge, Card, ProgressBar, Skeleton } from '@/components/ui';
import { ProjectStatusBadge, RiskBadge } from '@/components/app/StatusBadges';

export default function ProjectManagerDashboardPage() {
  const progressQ = useQuery({
    queryKey: ['dashboard', 'progress'],
    queryFn: ({ signal }) => apiClient.getDashboardProjectProgress({ signal }).then((r) => r.data),
  });
  const itemsQ = useQuery({
    queryKey: ['work-items', 'pm-workload'],
    queryFn: ({ signal }) => apiClient.listWorkItems({ pageSize: 100 }, { signal }).then((r) => r.data),
  });

  const rows = progressQ.data ?? [];
  const items = itemsQ.data ?? [];

  // Derive live workload from assigned work items
  const workloadMap = new Map<string, { name: string; total: number; blocked: number; points: number }>();
  for (const it of items) {
    if (it.statusCategory === 'done') continue;
    const name = it.primaryOwnerName || 'Unassigned';
    const cur = workloadMap.get(name) ?? { name, total: 0, blocked: 0, points: 0 };
    cur.total += 1;
    if (it.isBlocked) cur.blocked += 1;
    cur.points += it.storyPoints ?? 0;
    workloadMap.set(name, cur);
  }
  const workload = Array.from(workloadMap.values()).sort((a, b) => b.points - a.points);

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">Project Manager Dashboard</h1>
        <p className="mt-1 text-sm text-fg-muted">
          Planned versus verified progress comparisons and live assigned workload. Leave-adjusted capacity planning arrives in Phase 7.
        </p>
      </div>

      {/* Planned vs Actual Cards */}
      {progressQ.isLoading ? (
        <Skeleton className="h-40 w-full" />
      ) : (
        <div className="grid gap-4 md:grid-cols-2">
          {rows.map((r) => (
            <Card key={r.projectId} className="p-5">
              <div className="flex items-start justify-between gap-2">
                <div>
                  <Link to={`/projects/${r.projectId}`} className="text-base font-semibold text-fg hover:text-primary">
                    <span className="mr-1.5 font-mono text-xs text-fg-muted">{r.projectKey}</span>
                    {r.projectName}
                  </Link>
                  <p className="mt-0.5 text-xs text-fg-muted">
                    {r.doneItems} of {r.totalItems} work items verified done · {r.blockedItems} blocked
                  </p>
                </div>
                <div className="flex items-center gap-1.5">
                  <ProjectStatusBadge status={r.status} />
                  <RiskBadge level={r.riskLevel} />
                </div>
              </div>
              <div className="mt-4 space-y-2 text-xs tabular-nums">
                <div className="flex justify-between">
                  <span className="text-fg-muted">Planned progress</span>
                  <span className="font-semibold text-fg">{r.plannedProgressPct.toFixed(0)}%</span>
                </div>
                <ProgressBar value={r.plannedProgressPct} tone="primary" />
                <div className="flex justify-between pt-1">
                  <span className="text-fg-muted">Actual verified (item count)</span>
                  <span className="font-semibold text-fg">{r.actualProgressPct.toFixed(0)}%</span>
                </div>
                <ProgressBar
                  value={r.actualProgressPct}
                  tone={r.progressGapPct > 25 ? 'critical' : r.progressGapPct > 10 ? 'warning' : 'success'}
                />
                <p className="pt-1 text-fg-secondary">
                  Gap: <strong className="text-fg">{r.progressGapPct.toFixed(0)} percentage points</strong>
                </p>
              </div>
            </Card>
          ))}
        </div>
      )}

      {/* Workload Table */}
      <Card className="overflow-hidden">
        <div className="flex items-center justify-between border-b border-border px-5 py-3.5">
          <h2 className="text-base font-semibold text-fg">Assigned Open Workload (Live)</h2>
          <Badge tone="neutral">40h capacity baseline in Phase 7</Badge>
        </div>
        <div className="scroll-thin overflow-x-auto">
          <table className="w-full min-w-[600px] text-left text-sm">
            <thead className="border-b border-border bg-surface-secondary/60 text-xs font-semibold text-fg-secondary">
              <tr>
                <th className="px-4 py-2.5">Assignee</th>
                <th className="px-4 py-2.5">Open Tasks</th>
                <th className="px-4 py-2.5">Blocked Tasks</th>
                <th className="px-4 py-2.5">Story Points</th>
                <th className="px-4 py-2.5">Recommended Action</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {workload.map((w) => (
                <tr key={w.name}>
                  <td className="px-4 py-2.5 font-medium text-fg">{w.name}</td>
                  <td className="px-4 py-2.5 tabular-nums">{w.total}</td>
                  <td className="px-4 py-2.5 tabular-nums">{w.blocked}</td>
                  <td className="px-4 py-2.5 tabular-nums">{w.points}</td>
                  <td className="px-4 py-2.5 text-xs text-fg-secondary">
                    {w.blocked > 0 ? 'Resolve active blocker' : w.points > 12 ? 'Consider rebalancing load' : 'Capacity nominal'}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Card>
    </div>
  );
}
