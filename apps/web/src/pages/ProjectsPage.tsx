import { useState } from 'react';
import { Link } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Archive, Grid3X3, List, Plus, RotateCcw, Search } from 'lucide-react';
import type { Project } from '@projectos/shared-types';
import { apiClient } from '@/configuration/env';
import { useToast } from '@/providers/ToastProvider';
import { useUIStore } from '@/stores/uiStore';
import { Button, Card, EmptyState, ErrorState, Input, ProgressBar, Select, Skeleton } from '@/components/ui';
import { PriorityBadge, ProjectStatusBadge } from '@/components/app/StatusBadges';
import { formatDate } from '@/utils/format';

export default function ProjectsPage() {
  const qc = useQueryClient();
  const { push } = useToast();
  const { setQuickCreateOpen } = useUIStore();

  const [view, setView] = useState<'list' | 'grid'>('list');
  const [search, setSearch] = useState('');
  const [status, setStatus] = useState('');
  const [sortBy, setSortBy] = useState<'updated_at' | 'name' | 'key' | 'target_date' | 'priority'>('updated_at');
  const [includeArchived, setIncludeArchived] = useState(false);

  const projectsQ = useQuery({
    queryKey: ['projects', { search, status, sortBy, includeArchived }],
    queryFn: ({ signal }) =>
      apiClient.listProjects({ search: search || undefined, status: status || undefined, sortBy, sortDir: sortBy === 'name' || sortBy === 'key' ? 'asc' : 'desc', includeArchived, pageSize: 50 }, { signal }),
  });

  const archiveMutation = useMutation({
    mutationFn: (p: Project) => apiClient.archiveProject(p.id, p.version),
    onSuccess: (res) => {
      push(`Archived ${res.data.key}`, { tone: 'success' });
      void qc.invalidateQueries({ queryKey: ['projects'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
    onError: (err) => {
      push('Archive failed', { description: err instanceof Error ? err.message : 'Error', tone: 'critical' });
    },
  });

  const restoreMutation = useMutation({
    mutationFn: (p: Project) => apiClient.restoreProject(p.id, p.version),
    onSuccess: (res) => {
      push(`Restored ${res.data.key}`, { tone: 'success' });
      void qc.invalidateQueries({ queryKey: ['projects'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
    onError: (err) => {
      push('Restore failed', { description: err instanceof Error ? err.message : 'Error', tone: 'critical' });
    },
  });

  const projects = projectsQ.data?.data ?? [];

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">Projects</h1>
          <p className="mt-1 text-sm text-fg-muted">
            Database-backed portfolio projects. Create, edit, and archive directly in PostgreSQL.
          </p>
        </div>
        <Button onClick={() => setQuickCreateOpen(true)}>
          <Plus className="h-4 w-4" /> Create Project
        </Button>
      </div>

      {/* Filters */}
      <Card className="flex flex-wrap items-center gap-3 p-3">
        <div className="relative min-w-[220px] flex-1">
          <Search className="pointer-events-none absolute left-3 top-3 h-4 w-4 text-fg-muted" />
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Filter by project key or name…"
            className="pl-9"
            aria-label="Filter projects"
          />
        </div>
        <Select value={status} onChange={(e) => setStatus(e.target.value)} className="w-40" aria-label="Filter by status">
          <option value="">All statuses</option>
          <option value="planned">Planned</option>
          <option value="active">Active</option>
          <option value="at_risk">At Risk</option>
          <option value="delayed">Delayed</option>
          <option value="completed">Completed</option>
        </Select>
        <Select value={sortBy} onChange={(e) => setSortBy(e.target.value as typeof sortBy)} className="w-40" aria-label="Sort projects">
          <option value="updated_at">Sort: Updated</option>
          <option value="name">Sort: Name</option>
          <option value="key">Sort: Key</option>
          <option value="priority">Sort: Priority</option>
          <option value="target_date">Sort: Target Date</option>
        </Select>
        <label className="flex items-center gap-2 text-xs text-fg-secondary select-none cursor-pointer">
          <input
            type="checkbox"
            checked={includeArchived}
            onChange={(e) => setIncludeArchived(e.target.checked)}
            className="h-4 w-4 rounded border-border"
          />
          Include archived
        </label>
        <div className="flex rounded-md border border-border p-0.5">
          <button
            type="button"
            aria-label="List view"
            onClick={() => setView('list')}
            className={`rounded p-1.5 ${view === 'list' ? 'bg-primary-soft text-primary' : 'text-fg-muted hover:text-fg'}`}
          >
            <List className="h-4 w-4" />
          </button>
          <button
            type="button"
            aria-label="Grid view"
            onClick={() => setView('grid')}
            className={`rounded p-1.5 ${view === 'grid' ? 'bg-primary-soft text-primary' : 'text-fg-muted hover:text-fg'}`}
          >
            <Grid3X3 className="h-4 w-4" />
          </button>
        </div>
      </Card>

      {projectsQ.isError ? (
        <ErrorState message={projectsQ.error instanceof Error ? projectsQ.error.message : 'Failed to load projects'} onRetry={() => void projectsQ.refetch()} />
      ) : projectsQ.isLoading ? (
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }).map((_, i) => <Skeleton key={i} className="h-36 w-full" />)}
        </div>
      ) : projects.length === 0 ? (
        <EmptyState
          title="No matching projects"
          description="Try clearing filters or create a new project in the development workspace."
          action={<Button onClick={() => setQuickCreateOpen(true)}>Create Project</Button>}
        />
      ) : view === 'list' ? (
        <Card className="overflow-hidden">
          <div className="scroll-thin overflow-x-auto">
            <table className="w-full min-w-[760px] text-left text-sm">
              <thead className="border-b border-border bg-surface-secondary/60 text-xs font-semibold text-fg-secondary">
                <tr>
                  <th className="px-4 py-3">Key</th>
                  <th className="px-4 py-3">Name</th>
                  <th className="px-4 py-3">Template</th>
                  <th className="px-4 py-3">Lead</th>
                  <th className="px-4 py-3">Status</th>
                  <th className="px-4 py-3">Priority</th>
                  <th className="px-4 py-3">Progress</th>
                  <th className="px-4 py-3">Target</th>
                  <th className="px-4 py-3 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {projects.map((p) => (
                  <tr key={p.id} className="hover:bg-surface-hover/50">
                    <td className="px-4 py-3 font-mono text-xs font-semibold text-primary">{p.key}</td>
                    <td className="px-4 py-3">
                      <Link to={`/projects/${p.id}`} className="font-medium text-fg hover:text-primary">
                        {p.name}
                      </Link>
                      <p className="text-xs text-fg-muted">{p.openItemsCount} open · {p.criticalBugsCount} crit bugs</p>
                    </td>
                    <td className="px-4 py-3 text-xs capitalize text-fg-secondary">{p.template.replace(/_/g, ' ')}</td>
                    <td className="px-4 py-3 text-fg-secondary">{p.leadName || '—'}</td>
                    <td className="px-4 py-3"><ProjectStatusBadge status={p.status} /></td>
                    <td className="px-4 py-3"><PriorityBadge priority={p.priority} /></td>
                    <td className="px-4 py-3 min-w-[120px]">
                      <div className="mb-1 text-[11px] tabular-nums text-fg-muted">{p.actualProgressPct.toFixed(0)}% verified</div>
                      <ProgressBar value={p.actualProgressPct} tone="success" />
                    </td>
                    <td className="px-4 py-3 tabular-nums text-fg-secondary">{formatDate(p.targetDate)}</td>
                    <td className="px-4 py-3 text-right">
                      {p.status !== 'archived' ? (
                        <Button
                          size="sm"
                          variant="ghost"
                          title="Archive project"
                          aria-label={`Archive ${p.key}`}
                          onClick={() => archiveMutation.mutate(p)}
                        >
                          <Archive className="h-3.5 w-3.5" />
                        </Button>
                      ) : (
                        <Button
                          size="sm"
                          variant="outline"
                          title="Restore project"
                          aria-label={`Restore ${p.key}`}
                          onClick={() => restoreMutation.mutate(p)}
                        >
                          <RotateCcw className="h-3.5 w-3.5" /> Restore
                        </Button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </Card>
      ) : (
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {projects.map((p) => (
            <Card key={p.id} className="flex flex-col justify-between p-5">
              <div>
                <div className="flex items-start justify-between gap-2">
                  <span className="font-mono text-xs font-semibold text-primary">{p.key}</span>
                  <ProjectStatusBadge status={p.status} />
                </div>
                <Link to={`/projects/${p.id}`} className="mt-1.5 block text-base font-semibold text-fg hover:text-primary">
                  {p.name}
                </Link>
                <p className="mt-1 line-clamp-2 text-xs text-fg-muted">{p.description || 'No description provided.'}</p>
              </div>
              <div className="mt-4 space-y-2">
                <div className="flex justify-between text-xs tabular-nums">
                  <span className="text-fg-muted">Verified progress</span>
                  <span className="font-semibold text-fg">{p.actualProgressPct.toFixed(0)}%</span>
                </div>
                <ProgressBar value={p.actualProgressPct} tone="success" />
                <div className="flex items-center justify-between pt-2 text-[11px] text-fg-muted">
                  <span>{p.openItemsCount} open items</span>
                  <span>Target {formatDate(p.targetDate)}</span>
                </div>
              </div>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
