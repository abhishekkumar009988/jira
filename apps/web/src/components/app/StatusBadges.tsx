import { AlertTriangle, Bookmark, Bug, CheckSquare, FlaskConical, GitBranch, Layers, Siren, Sparkles } from 'lucide-react';
import { Badge } from '@/components/ui';
import type { BadgeTone } from '@/components/ui';
import type { ProjectStatus, WorkItemPriority } from '@projectos/shared-types';

export function PriorityBadge({ priority }: { priority: WorkItemPriority | string }) {
  const tone: BadgeTone =
    priority === 'critical' ? 'critical' : priority === 'high' ? 'warning' : priority === 'medium' ? 'primary' : 'neutral';
  return <Badge tone={tone}>{priority.toUpperCase()}</Badge>;
}

export function ProjectStatusBadge({ status }: { status: ProjectStatus | string }) {
  const map: Record<string, { label: string; tone: BadgeTone }> = {
    planned: { label: 'Planned', tone: 'neutral' },
    active: { label: 'Active', tone: 'success' },
    at_risk: { label: 'At Risk', tone: 'warning' },
    delayed: { label: 'Delayed', tone: 'critical' },
    completed: { label: 'Completed', tone: 'info' },
    archived: { label: 'Archived', tone: 'neutral' },
  };
  const cfg = map[status] ?? { label: status, tone: 'neutral' };
  return <Badge tone={cfg.tone}>{cfg.label}</Badge>;
}

export function RiskBadge({ level }: { level: 'low' | 'medium' | 'high' | 'critical' | string }) {
  const tone: BadgeTone =
    level === 'critical' ? 'critical' : level === 'high' ? 'warning' : level === 'medium' ? 'info' : 'success';
  return <Badge tone={tone}>{level.toUpperCase()}</Badge>;
}

export function WorkTypeIcon({ typeKey, className = 'h-4 w-4' }: { typeKey: string; className?: string }) {
  switch (typeKey) {
    case 'bug':
      return <Bug className={`${className} text-critical`} aria-label="Bug" />;
    case 'story':
      return <Bookmark className={`${className} text-success`} aria-label="Story" />;
    case 'epic':
      return <Layers className={`${className} text-primary`} aria-label="Epic" />;
    case 'subtask':
      return <GitBranch className={`${className} text-info`} aria-label="Subtask" />;
    case 'improvement':
      return <Sparkles className={`${className} text-info`} aria-label="Improvement" />;
    case 'spike':
      return <FlaskConical className={`${className} text-warning`} aria-label="Spike" />;
    case 'incident':
      return <Siren className={`${className} text-critical`} aria-label="Incident" />;
    default:
      return <CheckSquare className={`${className} text-primary`} aria-label="Task" />;
  }
}

export function BlockedBadge({ reason }: { reason?: string | null }) {
  return (
    <Badge tone="critical" className="gap-1">
      <AlertTriangle className="h-3 w-3" aria-hidden="true" />
      <span title={reason || 'Blocked'}>Blocked</span>
    </Badge>
  );
}

export function FeaturePreviewNotice({
  phase,
  dependency,
}: {
  phase: string;
  dependency: string;
}) {
  return (
    <div className="mb-4 flex flex-wrap items-center gap-2 rounded-lg border border-warning/30 bg-warning-soft px-3 py-2 text-xs text-warning-fg">
      <Badge tone="warning">Preview — {phase}</Badge>
      <span>{dependency}</span>
    </div>
  );
}
