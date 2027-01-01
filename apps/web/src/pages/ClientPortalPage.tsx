import { useQuery } from '@tanstack/react-query';
import { ShieldCheck } from 'lucide-react';
import { apiClient } from '@/configuration/env';
import { Badge, Card, ProgressBar } from '@/components/ui';
import { FeaturePreviewNotice, ProjectStatusBadge } from '@/components/app/StatusBadges';
import { formatDate } from '@/utils/format';

export default function ClientPortalPage() {
  const { data: projectsRes } = useQuery({
    queryKey: ['projects', 'client-visible'],
    queryFn: ({ signal }) => apiClient.listProjects({ pageSize: 50 }, { signal }),
  });

  // Strict client-safe projection: only client_visible projects, zero internal comments/logs/code/salaries.
  const visibleProjects = (projectsRes?.data ?? []).filter((p) => p.visibility === 'client_visible');

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">Client Portal Preview</h1>
        <p className="mt-1 text-sm text-fg-muted">
          Simplified customer-safe view. Internal comments, source code, private GitHub data, error logs, and financial salaries are strictly excluded.
        </p>
      </div>

      <FeaturePreviewNotice
        phase="Phase 6 & 10"
        dependency="Production external client authentication, tenant-isolated customer APIs, approvals, and live invoices ship in Phases 6 and 10."
      />

      <div className="flex items-center gap-2 rounded-lg border border-success/30 bg-success-soft p-3 text-xs text-success-fg">
        <ShieldCheck className="h-4 w-4 shrink-0" />
        <span>Showing only projects explicitly marked <strong>client_visible</strong> using a restricted display model.</span>
      </div>

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {visibleProjects.map((p) => (
          <Card key={p.id} className="p-5">
            <div className="flex items-start justify-between gap-2">
              <h2 className="text-base font-semibold text-fg">{p.name}</h2>
              <ProjectStatusBadge status={p.status} />
            </div>
            <p className="mt-1.5 text-xs text-fg-muted">{p.description}</p>
            <div className="mt-4 space-y-1.5 text-xs tabular-nums">
              <div className="flex justify-between">
                <span className="text-fg-muted">Overall Delivery Progress</span>
                <span className="font-semibold text-fg">{p.actualProgressPct.toFixed(0)}%</span>
              </div>
              <ProgressBar value={p.actualProgressPct} tone="success" />
              <p className="pt-2 text-fg-secondary">Expected Target: <strong>{formatDate(p.targetDate)}</strong></p>
            </div>
            <div className="mt-4 flex flex-wrap gap-1.5">
              <Badge tone="neutral">Demo Links — Phase 6</Badge>
              <Badge tone="neutral">Invoices — Phase 10</Badge>
            </div>
          </Card>
        ))}
      </div>
    </div>
  );
}
