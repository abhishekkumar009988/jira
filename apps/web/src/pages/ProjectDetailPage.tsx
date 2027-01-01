import { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { ArrowLeft, Save } from 'lucide-react';
import { apiClient } from '@/configuration/env';
import { useToast } from '@/providers/ToastProvider';
import { useUIStore } from '@/stores/uiStore';
import { Badge, Button, Card, ErrorState, Input, Label, ProgressBar, Select, Skeleton, Textarea } from '@/components/ui';
import { BlockedBadge, PriorityBadge, ProjectStatusBadge, WorkTypeIcon } from '@/components/app/StatusBadges';
import { formatDate } from '@/utils/format';

export default function ProjectDetailPage() {
  const { id } = useParams<{ id: string }>();
  const qc = useQueryClient();
  const { push } = useToast();
  const { setSelectedWorkItemId } = useUIStore();

  const projectQ = useQuery({
    queryKey: ['project', id],
    queryFn: ({ signal }) => (id ? apiClient.getProject(id, { signal }).then((r) => r.data) : null),
    enabled: Boolean(id),
  });

  const itemsQ = useQuery({
    queryKey: ['work-items', 'by-project', projectQ.data?.id],
    queryFn: ({ signal }) =>
      projectQ.data ? apiClient.listWorkItems({ projectId: projectQ.data.id, pageSize: 100 }, { signal }).then((r) => r.data) : [],
    enabled: Boolean(projectQ.data?.id),
  });

  const p = projectQ.data;
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [status, setStatus] = useState<'planned' | 'active' | 'at_risk' | 'delayed' | 'completed' | 'archived'>('active');
  const [priority, setPriority] = useState<'low' | 'medium' | 'high' | 'critical'>('medium');

  useEffect(() => {
    if (p) {
      setName(p.name);
      setDescription(p.description);
      setStatus(p.status);
      setPriority(p.priority);
    }
  }, [p]);

  const updateMutation = useMutation({
    mutationFn: () =>
      apiClient.updateProject(p!.id, { name, description, status, priority, version: p!.version }),
    onSuccess: (res) => {
      push(`Saved ${res.data.key} (v${res.data.version})`, { tone: 'success' });
      void qc.invalidateQueries({ queryKey: ['project', id] });
      void qc.invalidateQueries({ queryKey: ['projects'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
    onError: (err) => {
      push('Update failed', { description: err instanceof Error ? err.message : 'Error', tone: 'critical' });
    },
  });

  if (projectQ.isLoading) return <Skeleton className="h-64 w-full" />;
  if (projectQ.isError || !p) return <ErrorState message="Project could not be loaded." onRetry={() => void projectQ.refetch()} />;

  return (
    <div className="space-y-6">
      <div>
        <Link to="/projects" className="mb-2 inline-flex items-center gap-1 text-xs font-medium text-fg-muted hover:text-fg">
          <ArrowLeft className="h-3.5 w-3.5" /> Back to projects
        </Link>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-3">
            <span className="rounded-md bg-primary-soft px-2.5 py-1 font-mono text-sm font-semibold text-primary-soft-fg">{p.key}</span>
            <h1 className="text-[26px] font-semibold tracking-tight text-fg">{p.name}</h1>
            <ProjectStatusBadge status={p.status} />
            <Badge tone="neutral">v{p.version}</Badge>
          </div>
          <Link to="/boards">
            <Button variant="outline" size="sm">Open Board</Button>
          </Link>
        </div>
      </div>

      <div className="grid gap-5 lg:grid-cols-3">
        {/* Editable Project Details */}
        <Card className="space-y-4 p-5 lg:col-span-2">
          <h2 className="text-base font-semibold text-fg">Project Settings</h2>
          <div>
            <Label htmlFor="pd-name">Project Name</Label>
            <Input id="pd-name" value={name} onChange={(e) => setName(e.target.value)} />
          </div>
          <div>
            <Label htmlFor="pd-desc">Description</Label>
            <Textarea id="pd-desc" value={description} onChange={(e) => setDescription(e.target.value)} />
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <div>
              <Label htmlFor="pd-status">Status</Label>
              <Select id="pd-status" value={status} onChange={(e) => setStatus(e.target.value as typeof status)}>
                <option value="planned">Planned</option>
                <option value="active">Active</option>
                <option value="at_risk">At Risk</option>
                <option value="delayed">Delayed</option>
                <option value="completed">Completed</option>
                <option value="archived">Archived</option>
              </Select>
            </div>
            <div>
              <Label htmlFor="pd-prio">Priority</Label>
              <Select id="pd-prio" value={priority} onChange={(e) => setPriority(e.target.value as typeof priority)}>
                <option value="low">Low</option>
                <option value="medium">Medium</option>
                <option value="high">High</option>
                <option value="critical">Critical</option>
              </Select>
            </div>
          </div>
          <div className="flex justify-end">
            <Button loading={updateMutation.isPending} onClick={() => updateMutation.mutate()}>
              <Save className="h-4 w-4" /> Save project
            </Button>
          </div>
        </Card>

        {/* Health Summary */}
        <Card className="space-y-4 p-5">
          <h2 className="text-base font-semibold text-fg">Health Snapshot</h2>
          <div className="space-y-2 text-xs tabular-nums">
            <div className="flex justify-between">
              <span className="text-fg-muted">Planned progress</span>
              <span className="font-semibold text-fg">{p.plannedProgressPct.toFixed(0)}%</span>
            </div>
            <ProgressBar value={p.plannedProgressPct} tone="primary" />
            <div className="flex justify-between pt-2">
              <span className="text-fg-muted">Verified completion</span>
              <span className="font-semibold text-fg">{p.actualProgressPct.toFixed(0)}%</span>
            </div>
            <ProgressBar value={p.actualProgressPct} tone="success" />
          </div>
          <div className="grid grid-cols-2 gap-2 pt-2 text-xs">
            <div className="rounded-md bg-surface-secondary p-2.5">
              <span className="text-fg-muted">Open Items</span>
              <p className="text-lg font-semibold tabular-nums">{p.openItemsCount}</p>
            </div>
            <div className="rounded-md bg-surface-secondary p-2.5">
              <span className="text-fg-muted">Critical Bugs</span>
              <p className="text-lg font-semibold tabular-nums text-critical">{p.criticalBugsCount}</p>
            </div>
            <div className="rounded-md bg-surface-secondary p-2.5">
              <span className="text-fg-muted">Start</span>
              <p className="font-medium tabular-nums">{formatDate(p.startDate)}</p>
            </div>
            <div className="rounded-md bg-surface-secondary p-2.5">
              <span className="text-fg-muted">Target</span>
              <p className="font-medium tabular-nums">{formatDate(p.targetDate)}</p>
            </div>
          </div>
        </Card>
      </div>

      {/* Project Work Items */}
      <Card className="overflow-hidden">
        <div className="flex items-center justify-between border-b border-border px-5 py-3.5">
          <h2 className="text-base font-semibold text-fg">Work Items ({itemsQ.data?.length ?? 0})</h2>
        </div>
        <div className="scroll-thin overflow-x-auto">
          <table className="w-full min-w-[680px] text-left text-sm">
            <thead className="border-b border-border bg-surface-secondary/60 text-xs font-semibold text-fg-secondary">
              <tr>
                <th className="px-4 py-2.5">Key</th>
                <th className="px-4 py-2.5">Summary</th>
                <th className="px-4 py-2.5">Status</th>
                <th className="px-4 py-2.5">Priority</th>
                <th className="px-4 py-2.5">Owner</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {(itemsQ.data ?? []).map((it) => (
                <tr key={it.id} className="hover:bg-surface-hover/50">
                  <td className="px-4 py-2.5 font-mono text-xs font-semibold text-primary">
                    <span className="inline-flex items-center gap-1.5">
                      <WorkTypeIcon typeKey={it.workTypeKey} className="h-3.5 w-3.5" />
                      {it.key}
                    </span>
                  </td>
                  <td className="px-4 py-2.5">
                    <button type="button" onClick={() => setSelectedWorkItemId(it.id)} className="text-left font-medium text-fg hover:text-primary">
                      {it.summary}
                    </button>
                    {it.isBlocked ? <span className="ml-2 inline-flex"><BlockedBadge reason={it.blockedReason} /></span> : null}
                  </td>
                  <td className="px-4 py-2.5"><Badge tone="neutral">{it.statusName}</Badge></td>
                  <td className="px-4 py-2.5"><PriorityBadge priority={it.priority} /></td>
                  <td className="px-4 py-2.5 text-fg-secondary">{it.primaryOwnerName || '—'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Card>
    </div>
  );
}
