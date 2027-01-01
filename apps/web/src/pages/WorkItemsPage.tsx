import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { Plus, Search } from 'lucide-react';
import { apiClient } from '@/configuration/env';
import { useUIStore } from '@/stores/uiStore';
import { Avatar, Badge, Button, Card, EmptyState, ErrorState, Input, Select, Skeleton } from '@/components/ui';
import { BlockedBadge, PriorityBadge, WorkTypeIcon } from '@/components/app/StatusBadges';
import { formatDate } from '@/utils/format';

export default function WorkItemsPage({ bugsOnly = false, title = 'All Work Items' }: { bugsOnly?: boolean; title?: string }) {
  const [searchParams] = useSearchParams();
  const { setSelectedWorkItemId, setQuickCreateOpen } = useUIStore();
  const [rawSearch, setRawSearch] = useState('');
  const [search, setSearch] = useState('');
  const [priority, setPriority] = useState('');
  const [projectId, setProjectId] = useState('');
  const [blockedOnly, setBlockedOnly] = useState(false);

  useEffect(() => {
    const deepItem = searchParams.get('item');
    if (deepItem) {
      setSelectedWorkItemId(deepItem);
    }
  }, [searchParams, setSelectedWorkItemId]);

  useEffect(() => {
    const t = window.setTimeout(() => setSearch(rawSearch.trim()), 200);
    return () => window.clearTimeout(t);
  }, [rawSearch]);

  const projectsQ = useQuery({
    queryKey: ['projects', 'dropdown'],
    queryFn: ({ signal }) => apiClient.listProjects({ pageSize: 50 }, { signal }),
  });

  const itemsQ = useQuery({
    queryKey: ['work-items', { search, priority, projectId, blockedOnly }],
    queryFn: ({ signal }) =>
      apiClient.listWorkItems(
        {
          search: search || undefined,
          priority: priority || undefined,
          projectId: projectId || undefined,
          isBlocked: blockedOnly ? true : undefined,
          pageSize: 100,
        },
        { signal },
      ),
  });

  const rawItems = itemsQ.data?.data ?? [];
  const items = bugsOnly ? rawItems.filter((i) => i.workTypeKey === 'bug') : rawItems;

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">{title}</h1>
          <p className="mt-1 text-sm text-fg-muted">
            Click any row to open the version-aware Task Detail Panel. Showing {items.length} item(s).
          </p>
        </div>
        <Button onClick={() => setQuickCreateOpen(true)}>
          <Plus className="h-4 w-4" /> Create Work Item
        </Button>
      </div>

      <Card className="flex flex-wrap items-center gap-3 p-3">
        <div className="relative min-w-[220px] flex-1">
          <Search className="pointer-events-none absolute left-3 top-3 h-4 w-4 text-fg-muted" />
          <Input
            value={rawSearch}
            onChange={(e) => setRawSearch(e.target.value)}
            placeholder="Full-text search (e.g. PAN, STAR-501, invoice)…"
            className="pl-9"
            aria-label="Search work items"
          />
        </div>
        <Select value={projectId} onChange={(e) => setProjectId(e.target.value)} className="w-48" aria-label="Filter by project">
          <option value="">All projects</option>
          {(projectsQ.data?.data ?? []).map((p) => (
            <option key={p.id} value={p.id}>
              {p.key} — {p.name}
            </option>
          ))}
        </Select>
        <Select value={priority} onChange={(e) => setPriority(e.target.value)} className="w-36" aria-label="Filter by priority">
          <option value="">All priorities</option>
          <option value="critical">Critical</option>
          <option value="high">High</option>
          <option value="medium">Medium</option>
          <option value="low">Low</option>
        </Select>
        <label className="flex items-center gap-2 text-xs text-fg-secondary cursor-pointer">
          <input
            type="checkbox"
            checked={blockedOnly}
            onChange={(e) => setBlockedOnly(e.target.checked)}
            className="h-4 w-4 rounded border-border"
          />
          Blocked only
        </label>
      </Card>

      {itemsQ.isError ? (
        <ErrorState message={itemsQ.error instanceof Error ? itemsQ.error.message : 'Failed to load items'} onRetry={() => void itemsQ.refetch()} />
      ) : itemsQ.isLoading ? (
        <div className="space-y-2">{Array.from({ length: 6 }).map((_, i) => <Skeleton key={i} className="h-12 w-full" />)}</div>
      ) : items.length === 0 ? (
        <EmptyState
          title="No work items found"
          description="Adjust your search filters or create a new task."
          action={<Button onClick={() => setQuickCreateOpen(true)}>Create Work Item</Button>}
        />
      ) : (
        <Card className="overflow-hidden">
          <div className="scroll-thin overflow-x-auto">
            <table className="w-full min-w-[820px] text-left text-sm">
              <thead className="border-b border-border bg-surface-secondary/60 text-xs font-semibold text-fg-secondary">
                <tr>
                  <th className="px-4 py-3">Key</th>
                  <th className="px-4 py-3">Summary</th>
                  <th className="px-4 py-3">Status</th>
                  <th className="px-4 py-3">Priority</th>
                  <th className="px-4 py-3">Owner</th>
                  <th className="px-4 py-3">Points</th>
                  <th className="px-4 py-3">Due</th>
                  <th className="px-4 py-3">Ver</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {items.map((it) => (
                  <tr
                    key={it.id}
                    onClick={() => setSelectedWorkItemId(it.id)}
                    className="cursor-pointer hover:bg-surface-hover/60"
                  >
                    <td className="px-4 py-3 whitespace-nowrap">
                      <span className="inline-flex items-center gap-1.5 font-mono text-xs font-semibold text-primary">
                        <WorkTypeIcon typeKey={it.workTypeKey} className="h-3.5 w-3.5" />
                        {it.key}
                      </span>
                    </td>
                    <td className="px-4 py-3">
                      <div className="flex flex-wrap items-center gap-1.5">
                        <span className="font-medium text-fg">{it.summary}</span>
                        {it.isBlocked ? <BlockedBadge reason={it.blockedReason} /> : null}
                        {it.labels.map((l) => (
                          <Badge key={l.id} tone="info">{l.name}</Badge>
                        ))}
                      </div>
                    </td>
                    <td className="px-4 py-3 whitespace-nowrap"><Badge tone="neutral">{it.statusName}</Badge></td>
                    <td className="px-4 py-3"><PriorityBadge priority={it.priority} /></td>
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-2">
                        <Avatar name={it.primaryOwnerName} size="sm" />
                        <span className="truncate text-xs text-fg-secondary">{it.primaryOwnerName || 'Unassigned'}</span>
                      </div>
                    </td>
                    <td className="px-4 py-3 tabular-nums text-fg-secondary">{it.storyPoints ?? '—'}</td>
                    <td className="px-4 py-3 tabular-nums text-fg-secondary whitespace-nowrap">{formatDate(it.dueDate)}</td>
                    <td className="px-4 py-3 font-mono text-xs text-fg-muted">v{it.version}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </Card>
      )}
    </div>
  );
}
