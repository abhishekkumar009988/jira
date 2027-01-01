import { Link } from 'react-router-dom';
import { Lock } from 'lucide-react';
import { Badge, Button, Card } from '@/components/ui';
import { FeaturePreviewNotice } from '@/components/app/StatusBadges';

interface PreviewSpec {
  title: string;
  phase: string;
  description: string;
  dependency: string;
  capabilities: string[];
  disabledActions?: string[];
  sampleRows?: Array<{ label: string; value: string; status: string }>;
}

export function PlannedFeaturePage({ spec }: { spec: PreviewSpec }) {
  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">{spec.title}</h1>
          <p className="mt-1 max-w-3xl text-sm text-fg-muted">{spec.description}</p>
        </div>
        <Badge tone="warning">Preview — {spec.phase}</Badge>
      </div>

      <FeaturePreviewNotice phase={spec.phase} dependency={spec.dependency} />

      <div className="grid gap-4 lg:grid-cols-3">
        <Card className="p-5 lg:col-span-2">
          <h2 className="mb-3 text-base font-semibold text-fg">Planned Capabilities</h2>
          <ul className="grid gap-2 sm:grid-cols-2 text-sm text-fg-secondary">
            {spec.capabilities.map((c) => (
              <li key={c} className="flex items-start gap-2 rounded-md bg-surface-secondary/60 px-3 py-2">
                <span className="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-primary" />
                <span>{c}</span>
              </li>
            ))}
          </ul>

          {spec.disabledActions && spec.disabledActions.length > 0 ? (
            <div className="mt-5 border-t border-border pt-4">
              <p className="mb-2 flex items-center gap-1.5 text-xs font-semibold text-fg-muted">
                <Lock className="h-3.5 w-3.5" /> Actions Disabled Until {spec.phase}
              </p>
              <div className="flex flex-wrap gap-2">
                {spec.disabledActions.map((a) => (
                  <Button key={a} size="sm" variant="outline" disabled title={`Scheduled for ${spec.phase}`}>
                    {a}
                  </Button>
                ))}
              </div>
            </div>
          ) : null}
        </Card>

        <Card className="p-5">
          <h2 className="mb-3 text-base font-semibold text-fg">Contract Summary</h2>
          <div className="space-y-2.5 text-xs">
            {(spec.sampleRows ?? [
              { label: 'Backend Status', value: 'Contract documented', status: 'Pending' },
              { label: 'Database Schema', value: 'Planned post-Phase 2', status: 'Pending' },
              { label: 'External Calls', value: 'None executed', status: 'Safe' },
            ]).map((row) => (
              <div key={row.label} className="flex items-center justify-between gap-2 rounded-md border border-border px-3 py-2">
                <div>
                  <p className="text-fg-muted">{row.label}</p>
                  <p className="font-medium text-fg">{row.value}</p>
                </div>
                <Badge tone={row.status === 'Safe' ? 'success' : 'neutral'}>{row.status}</Badge>
              </div>
            ))}
          </div>
          <div className="mt-4 pt-3 border-t border-border">
            <Link to="/projects" className="text-xs font-medium text-primary hover:underline">
              Return to live Projects workspace →
            </Link>
          </div>
        </Card>
      </div>
    </div>
  );
}

export function LandingPreviewPage() {
  return (
    <div className="mx-auto max-w-4xl space-y-6 py-6">
      <div className="rounded-xl border border-border bg-surface p-8 text-center shadow-sm">
        <Badge tone="primary">ProjectOS v0.2 — Phase 2 Dev Build</Badge>
        <h1 className="mt-4 text-4xl font-bold tracking-tight text-fg">
          Unified Engineering, Project &amp; Business Operations
        </h1>
        <p className="mx-auto mt-3 max-w-2xl text-base text-fg-secondary">
          Connects task tracking, verified progress, developer workflows, QA, customer support, and executive visibility in a single tenant-isolated platform.
        </p>
        <div className="mt-6 flex flex-wrap justify-center gap-3">
          <Link to="/"><Button size="lg">Open Live Overview</Button></Link>
          <Link to="/boards"><Button size="lg" variant="outline">Explore Kanban Board</Button></Link>
        </div>
      </div>
    </div>
  );
}
