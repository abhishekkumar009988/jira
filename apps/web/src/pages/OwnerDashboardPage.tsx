import { useMemo } from 'react';
import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { AlertTriangle, ArrowRight, Bot, Bug, CheckCircle2, Clock, FolderKanban, ShieldAlert, Users, Wallet } from 'lucide-react';
import { apiClient } from '@/configuration/env';
import { useUIStore } from '@/stores/uiStore';
import { Badge, Button, Card, ErrorState, ProgressBar, Skeleton } from '@/components/ui';
import { ProjectStatusBadge, RiskBadge } from '@/components/app/StatusBadges';
import { EChartBox } from '@/components/app/EChartCard';
import type { ProjectOSEChartOption } from '@/components/app/EChartCard';
import { formatDate, formatPercent, formatRelativeTime } from '@/utils/format';

export default function OwnerDashboardPage() {
  const { setQuickCreateOpen } = useUIStore();

  const summaryQ = useQuery({
    queryKey: ['dashboard', 'summary'],
    queryFn: ({ signal }) => apiClient.getDashboardSummary({ signal }).then((r) => r.data),
  });
  const progressQ = useQuery({
    queryKey: ['dashboard', 'progress'],
    queryFn: ({ signal }) => apiClient.getDashboardProjectProgress({ signal }).then((r) => r.data),
  });
  const activityQ = useQuery({
    queryKey: ['dashboard', 'activity'],
    queryFn: ({ signal }) => apiClient.getDashboardActivity(8, { signal }).then((r) => r.data),
  });

  const s = summaryQ.data;
  const rows = progressQ.data ?? [];

  const statusChartOption = useMemo<ProjectOSEChartOption>(() => {
    const breakdown = s?.statusBreakdown ?? [];
    const primary = getComputedStyle(document.documentElement).getPropertyValue('--chart-1').trim() || '#3157D5';
    return {
      tooltip: { trigger: 'axis' },
      grid: { left: 32, right: 16, top: 16, bottom: 48 },
      xAxis: {
        type: 'category',
        data: breakdown.map((b) => b.statusName),
        axisLabel: { rotate: 22, fontSize: 11 },
      },
      yAxis: { type: 'value', minInterval: 1 },
      series: [
        {
          name: 'Work Items',
          type: 'bar',
          data: breakdown.map((b) => b.count),
          itemStyle: { color: primary, borderRadius: [4, 4, 0, 0] },
          barMaxWidth: 36,
        },
      ],
    };
  }, [s?.statusBreakdown]);

  const progressChartOption = useMemo<ProjectOSEChartOption>(() => {
    const success = getComputedStyle(document.documentElement).getPropertyValue('--chart-2').trim() || '#15803D';
    const muted = getComputedStyle(document.documentElement).getPropertyValue('--fg-muted').trim() || '#98A2B3';
    return {
      tooltip: { trigger: 'axis' },
      legend: { bottom: 0, textStyle: { fontSize: 11 } },
      grid: { left: 40, right: 16, top: 16, bottom: 46 },
      xAxis: { type: 'category', data: rows.map((r) => r.projectKey) },
      yAxis: { type: 'value', max: 100, axisLabel: { formatter: '{value}%' } },
      series: [
        { name: 'Planned %', type: 'bar', data: rows.map((r) => r.plannedProgressPct), itemStyle: { color: muted, borderRadius: [4, 4, 0, 0] } },
        { name: 'Actual Verified %', type: 'bar', data: rows.map((r) => r.actualProgressPct), itemStyle: { color: success, borderRadius: [4, 4, 0, 0] } },
      ],
    };
  }, [rows]);

  if (summaryQ.isError) {
    return (
      <ErrorState
        title="Could not connect to the ProjectOS API"
        message={summaryQ.error instanceof Error ? summaryQ.error.message : 'Check that the Go backend and PostgreSQL 17 are running.'}
        onRetry={() => void summaryQ.refetch()}
      />
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">Company Owner Overview</h1>
          <p className="mt-1 text-sm text-fg-muted">
            Live portfolio metrics computed directly from PostgreSQL development data. Financial and AI briefing sections are marked as Phase 9/10 previews.
          </p>
        </div>
        <div className="flex items-center gap-2">
          {s?.isCached ? <Badge tone="info">Redis Cached</Badge> : <Badge tone="neutral">Live DB Query</Badge>}
          <Link to="/boards">
            <Button variant="outline" size="sm">Open Board</Button>
          </Link>
          <Button size="sm" onClick={() => setQuickCreateOpen(true)}>New Work Item</Button>
        </div>
      </div>

      {/* Top KPI Cards */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
        {summaryQ.isLoading
          ? Array.from({ length: 10 }).map((_, i) => <Skeleton key={i} className="h-24 w-full" />)
          : [
              { label: 'Total Projects', value: s?.totalProjects ?? 0, icon: FolderKanban, tone: 'text-primary', hint: 'Non-archived projects in org' },
              { label: 'Active Projects', value: s?.activeProjects ?? 0, icon: CheckCircle2, tone: 'text-success', hint: 'Status = active' },
              { label: 'Delayed Projects', value: s?.delayedProjects ?? 0, icon: AlertTriangle, tone: 'text-critical', hint: 'Status = delayed' },
              { label: 'At-Risk Projects', value: s?.atRiskProjects ?? 0, icon: ShieldAlert, tone: 'text-warning', hint: 'Status = at_risk' },
              { label: 'Active Members', value: s?.totalEmployees ?? 0, icon: Users, tone: 'text-primary', hint: 'Active memberships' },
              { label: 'Open Work Items', value: s?.openWorkItems ?? 0, icon: FolderKanban, tone: 'text-info', hint: 'Non-terminal items' },
              { label: 'Open Bugs', value: s?.openBugs ?? 0, icon: Bug, tone: 'text-critical', hint: 'Non-terminal type = bug' },
              { label: 'Critical Bugs', value: s?.criticalBugs ?? 0, icon: ShieldAlert, tone: 'text-critical', hint: 'Open bug, priority = critical' },
              { label: 'Overdue Tasks', value: s?.overdueTasks ?? 0, icon: Clock, tone: 'text-warning', hint: 'Open with due_date < today' },
              { label: 'Blocked Items', value: s?.blockedItems ?? 0, icon: AlertTriangle, tone: 'text-warning', hint: 'Open with is_blocked = true' },
            ].map((kpi) => {
              const Icon = kpi.icon;
              return (
                <Card key={kpi.label} className="p-4" title={kpi.hint}>
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-xs font-medium text-fg-muted">{kpi.label}</span>
                    <Icon className={`h-4 w-4 shrink-0 ${kpi.tone}`} aria-hidden="true" />
                  </div>
                  <p className="mt-2 text-2xl font-semibold tabular-nums text-fg">{kpi.value}</p>
                </Card>
              );
            })}
      </div>

      {/* Charts */}
      <div className="grid gap-4 lg:grid-cols-2">
        <Card className="p-5">
          <div className="mb-3 flex items-center justify-between">
            <div>
              <h2 className="text-base font-semibold text-fg">Planned vs Actual Progress</h2>
              <p className="text-xs text-fg-muted">Actual progress derived from terminal work items per project (live DB).</p>
            </div>
            <Badge tone="success">Live</Badge>
          </div>
          <EChartBox option={progressChartOption} height={260} />
        </Card>

        <Card className="p-5">
          <div className="mb-3 flex items-center justify-between">
            <div>
              <h2 className="text-base font-semibold text-fg">Work Distribution by Workflow Stage</h2>
              <p className="text-xs text-fg-muted">Current count across all 8 delivery stages.</p>
            </div>
            <Badge tone="success">Live</Badge>
          </div>
          <EChartBox option={statusChartOption} height={260} />
        </Card>
      </div>

      {/* Project Health Table */}
      <Card className="overflow-hidden">
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border px-5 py-4">
          <div>
            <h2 className="text-base font-semibold text-fg">Project Health Matrix</h2>
            <p className="text-xs text-fg-muted">Calculated gaps compare planned targets against completed database items.</p>
          </div>
          <Link to="/projects" className="inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline">
            All projects <ArrowRight className="h-3.5 w-3.5" />
          </Link>
        </div>
        <div className="scroll-thin overflow-x-auto">
          <table className="w-full min-w-[820px] text-left text-sm">
            <thead className="border-b border-border bg-surface-secondary/60 text-xs font-semibold text-fg-secondary">
              <tr>
                <th className="px-4 py-3">Project</th>
                <th className="px-4 py-3">Client</th>
                <th className="px-4 py-3">Manager</th>
                <th className="px-4 py-3">Target</th>
                <th className="px-4 py-3">Planned vs Actual</th>
                <th className="px-4 py-3">Gap</th>
                <th className="px-4 py-3">Crit. Bugs</th>
                <th className="px-4 py-3">Status</th>
                <th className="px-4 py-3">Risk</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {rows.map((r) => (
                <tr key={r.projectId} className="hover:bg-surface-hover/50">
                  <td className="px-4 py-3">
                    <Link to={`/projects/${r.projectId}`} className="font-medium text-fg hover:text-primary">
                      <span className="mr-1.5 font-mono text-xs text-fg-muted">{r.projectKey}</span>
                      {r.projectName}
                    </Link>
                  </td>
                  <td className="px-4 py-3 text-fg-secondary">{r.clientName || 'Internal'}</td>
                  <td className="px-4 py-3 text-fg-secondary">{r.leadName || '—'}</td>
                  <td className="px-4 py-3 tabular-nums text-fg-secondary">{formatDate(r.targetDate)}</td>
                  <td className="px-4 py-3 min-w-[160px]">
                    <div className="mb-1 flex justify-between text-xs tabular-nums">
                      <span className="text-fg-muted">Plan {formatPercent(r.plannedProgressPct)}</span>
                      <span className="font-medium text-fg">Act {formatPercent(r.actualProgressPct)}</span>
                    </div>
                    <ProgressBar
                      value={r.actualProgressPct}
                      tone={r.progressGapPct > 30 ? 'critical' : r.progressGapPct > 15 ? 'warning' : 'success'}
                    />
                  </td>
                  <td className="px-4 py-3 tabular-nums font-medium text-fg">
                    {r.progressGapPct > 0 ? `-${r.progressGapPct.toFixed(0)}pp` : `+${Math.abs(r.progressGapPct).toFixed(0)}pp`}
                  </td>
                  <td className="px-4 py-3 tabular-nums font-medium text-fg">{r.criticalBugs}</td>
                  <td className="px-4 py-3"><ProjectStatusBadge status={r.status} /></td>
                  <td className="px-4 py-3"><RiskBadge level={r.riskLevel} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Card>

      {/* Bottom: Honest Previews (Financials & AI Briefing) + Live Activity */}
      <div className="grid gap-4 lg:grid-cols-3">
        <Card className="p-5">
          <div className="mb-2 flex items-center justify-between">
            <h2 className="flex items-center gap-2 text-sm font-semibold text-fg">
              <Wallet className="h-4 w-4 text-primary" />
              Financial Overview
            </h2>
            <Badge tone="warning">Preview — Phase 10</Badge>
          </div>
          <p className="mb-3 text-xs text-fg-muted">
            No live ledger or billing records are connected in Phase 2. Real budgets, invoices, expenses, and profitability calculations are scheduled for Phase 10.
          </p>
          <div className="grid grid-cols-2 gap-2 text-xs">
            {['Monthly Revenue', 'Actual Expenses', 'Pending Payments', 'AI Usage Cost'].map((label) => (
              <div key={label} className="rounded-md border border-dashed border-border p-2.5">
                <span className="text-fg-muted">{label}</span>
                <p className="mt-1 font-mono text-sm font-semibold text-fg-secondary">Pending Phase 10</p>
              </div>
            ))}
          </div>
        </Card>

        <Card className="p-5">
          <div className="mb-2 flex items-center justify-between">
            <h2 className="flex items-center gap-2 text-sm font-semibold text-fg">
              <Bot className="h-4 w-4 text-primary" />
              AI Daily Briefing
            </h2>
            <Badge tone="warning">AI Disabled</Badge>
          </div>
          <p className="mb-3 text-xs text-fg-muted">
            Provider is disabled by default (<code className="rounded bg-surface-secondary px-1 py-0.5 font-mono text-[11px]">AI_PROVIDER=disabled</code>). In Phase 9, every briefing insight will include:
          </p>
          <ul className="space-y-1 text-xs text-fg-secondary">
            <li>1. What happened &amp; why it happened</li>
            <li>2. Supporting DB / Git / test evidence links</li>
            <li>3. Business impact &amp; recommended action</li>
            <li>4. Responsible owner &amp; target timeline</li>
          </ul>
        </Card>

        <Card className="p-5">
          <div className="mb-3 flex items-center justify-between">
            <h2 className="text-sm font-semibold text-fg">Recent Workspace Activity</h2>
            <Badge tone="success">Live</Badge>
          </div>
          <div className="space-y-2.5">
            {(activityQ.data ?? []).map((a) => (
              <div key={a.id} className="border-b border-border pb-2 last:border-0 last:pb-0 text-xs">
                <p className="font-medium text-fg">{a.summary}</p>
                <p className="mt-0.5 text-fg-muted">
                  {a.actorName} · {formatRelativeTime(a.createdAt)}
                </p>
              </div>
            ))}
          </div>
        </Card>
      </div>
    </div>
  );
}
