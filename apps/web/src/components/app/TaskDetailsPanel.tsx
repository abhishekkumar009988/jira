import { useEffect, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AlertTriangle, Copy, GitBranch, MessageSquare, Send } from 'lucide-react';
import { ApiClientError } from '@projectos/api-client';
import { apiClient } from '@/configuration/env';
import { useToast } from '@/providers/ToastProvider';
import { useUIStore } from '@/stores/uiStore';
import {
  Alert,
  Avatar,
  Badge,
  Button,
  Drawer,
  Label,
  Select,
  Separator,
  Skeleton,
  Switch,
  Tabs,
  Textarea,
  Input,
} from '@/components/ui';
import { BlockedBadge, PriorityBadge, WorkTypeIcon } from './StatusBadges';
import { formatDate, formatRelativeTime } from '@/utils/format';

export function TaskDetailsPanel() {
  const qc = useQueryClient();
  const { push } = useToast();
  const { selectedWorkItemId, setSelectedWorkItemId } = useUIStore();
  const [activeTab, setActiveTab] = useState<'details' | 'comments' | 'history'>('details');

  const [summaryDraft, setSummaryDraft] = useState('');
  const [descDraft, setDescDraft] = useState('');
  const [acDraft, setAcDraft] = useState('');
  const [priorityDraft, setPriorityDraft] = useState<'low' | 'medium' | 'high' | 'critical'>('medium');
  const [blockedDraft, setBlockedDraft] = useState(false);
  const [blockedReasonDraft, setBlockedReasonDraft] = useState('');
  const [loadedVersion, setLoadedVersion] = useState<number>(1);
  const [conflictMessage, setConflictMessage] = useState<string | null>(null);
  const [conflictDetails, setConflictDetails] = useState<{ currentVersion?: number; latestSummary?: string } | null>(null);
  const [commentBody, setCommentBody] = useState('');

  const { data: item, isLoading, isError, refetch } = useQuery({
    queryKey: ['work-item', selectedWorkItemId],
    queryFn: ({ signal }) =>
      selectedWorkItemId ? apiClient.getWorkItem(selectedWorkItemId, { signal }).then((r) => r.data) : null,
    enabled: Boolean(selectedWorkItemId),
  });

  const { data: transitions = [] } = useQuery({
    queryKey: ['transitions', selectedWorkItemId],
    queryFn: ({ signal }) =>
      selectedWorkItemId ? apiClient.getWorkItemTransitions(selectedWorkItemId, { signal }).then((r) => r.data) : [],
    enabled: Boolean(selectedWorkItemId),
  });

  const { data: comments = [] } = useQuery({
    queryKey: ['comments', selectedWorkItemId],
    queryFn: ({ signal }) =>
      selectedWorkItemId ? apiClient.listComments(selectedWorkItemId, { signal }).then((r) => r.data) : [],
    enabled: Boolean(selectedWorkItemId) && activeTab === 'comments',
  });

  const { data: history = [] } = useQuery({
    queryKey: ['history', selectedWorkItemId],
    queryFn: ({ signal }) =>
      selectedWorkItemId ? apiClient.getWorkItemHistory(selectedWorkItemId, { signal }).then((r) => r.data) : [],
    enabled: Boolean(selectedWorkItemId) && activeTab === 'history',
  });

  // Hydrate drafts only when loading a new item or user explicitly reloads (never clobbering on conflict!)
  useEffect(() => {
    if (item && !conflictMessage) {
      setSummaryDraft(item.summary);
      setDescDraft(item.description);
      setAcDraft(item.acceptanceCriteria);
      setPriorityDraft(item.priority);
      setBlockedDraft(item.isBlocked);
      setBlockedReasonDraft(item.blockedReason ?? '');
      setLoadedVersion(item.version);
    }
  }, [item?.id, item?.version, conflictMessage]);

  useEffect(() => {
    setConflictMessage(null);
    setActiveTab('details');
  }, [selectedWorkItemId]);

  const updateMutation = useMutation({
    mutationFn: () =>
      apiClient.updateWorkItem(item!.id, {
        summary: summaryDraft,
        description: descDraft,
        acceptanceCriteria: acDraft,
        priority: priorityDraft,
        isBlocked: blockedDraft,
        blockedReason: blockedDraft ? blockedReasonDraft || 'Marked blocked in detail panel' : null,
        version: loadedVersion,
      }),
    onSuccess: (res) => {
      setConflictMessage(null);
      setLoadedVersion(res.data.version);
      push(`${res.data.key} saved`, { description: `Version updated to v${res.data.version}.`, tone: 'success' });
      void qc.invalidateQueries({ queryKey: ['work-item', item?.id] });
      void qc.invalidateQueries({ queryKey: ['work-items'] });
      void qc.invalidateQueries({ queryKey: ['boards'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
    onError: (err) => {
      if (err instanceof ApiClientError && err.isConflict) {
        setConflictMessage(err.message);
        setConflictDetails({
          currentVersion: typeof err.details?.currentVersion === 'number' ? err.details.currentVersion : undefined,
          latestSummary: typeof err.details?.latestSummary === 'string' ? err.details.latestSummary : undefined,
        });
        push('Version conflict detected', { description: 'Your draft has been preserved.', tone: 'warning' });
      } else {
        push('Failed to save changes', {
          description: err instanceof Error ? err.message : 'Unexpected error',
          tone: 'critical',
        });
      }
    },
  });

  const transitionMutation = useMutation({
    mutationFn: (toStatusId: string) =>
      apiClient.transitionWorkItem(item!.id, { toStatusId, version: loadedVersion }),
    onSuccess: (res) => {
      setConflictMessage(null);
      setLoadedVersion(res.data.version);
      push(`${res.data.key} moved to ${res.data.statusName}`, { tone: 'success' });
      void qc.invalidateQueries({ queryKey: ['work-item', item?.id] });
      void qc.invalidateQueries({ queryKey: ['work-items'] });
      void qc.invalidateQueries({ queryKey: ['boards'] });
      void qc.invalidateQueries({ queryKey: ['transitions', item?.id] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
    onError: (err) => {
      push('Status transition rejected', {
        description: err instanceof Error ? err.message : 'Unexpected error',
        tone: 'critical',
      });
    },
  });

  const commentMutation = useMutation({
    mutationFn: () => apiClient.createComment(item!.id, commentBody, true),
    onSuccess: () => {
      setCommentBody('');
      void qc.invalidateQueries({ queryKey: ['comments', item?.id] });
      void qc.invalidateQueries({ queryKey: ['work-item', item?.id] });
      push('Comment added', { tone: 'success' });
    },
  });

  if (!selectedWorkItemId) return null;

  return (
    <Drawer
      open={Boolean(selectedWorkItemId)}
      onClose={() => setSelectedWorkItemId(null)}
      subtitle={
        item ? (
          <>
            <WorkTypeIcon typeKey={item.workTypeKey} className="h-3.5 w-3.5" />
            <span className="font-medium text-fg-secondary">{item.projectName}</span>
            <span>/</span>
            <span className="font-mono font-semibold text-primary">{item.key}</span>
            <Badge tone="neutral">v{item.version}</Badge>
            <button
              type="button"
              aria-label={`Copy link to ${item.key}`}
              onClick={() => {
                const url = `${window.location.origin}/work-items?item=${encodeURIComponent(item.key)}`;
                void navigator.clipboard?.writeText(url);
                push(`Copied link for ${item.key}`, { tone: 'info' });
              }}
              className="inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[11px] font-medium text-fg-muted hover:bg-surface-hover hover:text-fg"
            >
              <Copy className="h-3 w-3" /> Copy link
            </button>
            {item.isBlocked ? <BlockedBadge reason={item.blockedReason} /> : null}
          </>
        ) : (
          'Loading work item…'
        )
      }
      title={item ? item.summary : 'Work Item Details'}
    >
      {isLoading ? (
        <div className="space-y-3">
          <Skeleton className="h-8 w-full" />
          <Skeleton className="h-24 w-full" />
          <Skeleton className="h-20 w-full" />
        </div>
      ) : isError || !item ? (
        <Alert tone="critical" title="Could not load work item">
          <Button size="sm" variant="outline" className="mt-2" onClick={() => void refetch()}>
            Retry
          </Button>
        </Alert>
      ) : (
        <div className="space-y-5">
          {conflictMessage ? (
            <Alert tone="warning" title="Version conflict — draft preserved">
              <p>{conflictMessage}</p>
              {conflictDetails?.currentVersion ? (
                <div className="mt-2 rounded-md border border-warning/30 bg-surface p-2 text-xs text-fg">
                  <p><strong>Server latest:</strong> v{conflictDetails.currentVersion}{conflictDetails.latestSummary ? ` — "${conflictDetails.latestSummary}"` : ''}</p>
                  <p className="mt-0.5"><strong>Your draft:</strong> v{loadedVersion} — "{summaryDraft}"</p>
                </div>
              ) : null}
              <div className="mt-2 flex flex-wrap gap-2">
                {conflictDetails?.currentVersion ? (
                  <Button
                    size="sm"
                    onClick={() => {
                      setLoadedVersion(conflictDetails.currentVersion!);
                      setConflictMessage(null);
                      setConflictDetails(null);
                    }}
                  >
                    Reapply draft onto v{conflictDetails.currentVersion}
                  </Button>
                ) : null}
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => {
                    setConflictMessage(null);
                    setConflictDetails(null);
                    void refetch();
                  }}
                >
                  Discard draft & reload latest
                </Button>
              </div>
            </Alert>
          ) : null}

          {/* Workflow Status Transition bar */}
          <div className="flex flex-wrap items-center gap-3 rounded-lg border border-border bg-surface-secondary/50 p-3">
            <div>
              <p className="text-[11px] font-semibold uppercase tracking-wider text-fg-muted">Status</p>
              <Badge tone="primary" className="mt-1">
                {item.statusName}
              </Badge>
            </div>
            <div className="flex-1 min-w-[180px]">
              <Label htmlFor="wi-transition" className="mb-1 text-[11px] uppercase tracking-wider text-fg-muted">
                Transition to
              </Label>
              <Select
                id="wi-transition"
                value=""
                disabled={transitionMutation.isPending}
                onChange={(e) => {
                  if (e.target.value) transitionMutation.mutate(e.target.value);
                }}
              >
                <option value="">Choose validated next status…</option>
                {transitions.map((t) => (
                  <option key={t.id} value={t.toStatusId}>
                    {t.toStatusName}
                  </option>
                ))}
              </Select>
            </div>
            <PriorityBadge priority={item.priority} />
          </div>

          <Tabs
            tabs={[
              { id: 'details', label: 'Details' },
              { id: 'comments', label: 'Comments', count: item.commentsCount },
              { id: 'history', label: 'History' },
            ]}
            active={activeTab}
            onChange={(id) => setActiveTab(id as 'details' | 'comments' | 'history')}
          />

          {activeTab === 'details' ? (
            <div className="space-y-4">
              <div>
                <Label htmlFor="wi-summary">Summary</Label>
                <Input id="wi-summary" value={summaryDraft} onChange={(e) => setSummaryDraft(e.target.value)} />
              </div>

              <div>
                <Label htmlFor="wi-desc">Description</Label>
                <Textarea id="wi-desc" value={descDraft} onChange={(e) => setDescDraft(e.target.value)} rows={4} />
              </div>

              <div>
                <Label htmlFor="wi-ac">Acceptance Criteria</Label>
                <Textarea id="wi-ac" value={acDraft} onChange={(e) => setAcDraft(e.target.value)} rows={5} />
              </div>

              <div className="grid gap-4 sm:grid-cols-2">
                <div>
                  <Label htmlFor="wi-prio">Priority</Label>
                  <Select
                    id="wi-prio"
                    value={priorityDraft}
                    onChange={(e) => setPriorityDraft(e.target.value as typeof priorityDraft)}
                  >
                    <option value="low">Low</option>
                    <option value="medium">Medium</option>
                    <option value="high">High</option>
                    <option value="critical">Critical</option>
                  </Select>
                </div>

                <div>
                  <Label>Primary Owner</Label>
                  <div className="flex h-10 items-center gap-2 rounded-md border border-border bg-surface-secondary/50 px-3 text-sm">
                    <Avatar name={item.primaryOwnerName} size="sm" />
                    <span className="truncate">{item.primaryOwnerName || 'Unassigned'}</span>
                  </div>
                </div>
              </div>

              <div className="rounded-lg border border-border p-3">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <AlertTriangle className="h-4 w-4 text-warning" />
                    <span className="text-sm font-medium text-fg">Mark as Blocked</span>
                  </div>
                  <Switch checked={blockedDraft} onChange={setBlockedDraft} label="Toggle blocked flag" />
                </div>
                {blockedDraft ? (
                  <Input
                    className="mt-2.5"
                    placeholder="Reason this work item is blocked…"
                    value={blockedReasonDraft}
                    onChange={(e) => setBlockedReasonDraft(e.target.value)}
                  />
                ) : null}
              </div>

              <div className="flex justify-end gap-2">
                <Button
                  loading={updateMutation.isPending}
                  disabled={Boolean(conflictMessage)}
                  onClick={() => updateMutation.mutate()}
                >
                  Save changes (v{loadedVersion})
                </Button>
              </div>

              <Separator />

              {/* Read-only metadata & future engineering links */}
              <div className="grid gap-3 text-xs sm:grid-cols-2">
                <div className="rounded-md bg-surface-secondary/60 p-2.5">
                  <span className="text-fg-muted">Sprint: </span>
                  <span className="font-medium text-fg">{item.sprintName || 'Unscheduled'}</span>
                </div>
                <div className="rounded-md bg-surface-secondary/60 p-2.5">
                  <span className="text-fg-muted">Due Date: </span>
                  <span className="font-medium tabular-nums text-fg">{formatDate(item.dueDate)}</span>
                </div>
                <div className="rounded-md bg-surface-secondary/60 p-2.5">
                  <span className="text-fg-muted">Story Points: </span>
                  <span className="font-medium tabular-nums text-fg">{item.storyPoints ?? '—'}</span>
                </div>
                <div className="rounded-md bg-surface-secondary/60 p-2.5">
                  <span className="text-fg-muted">Subtasks: </span>
                  <span className="font-medium tabular-nums text-fg">
                    {item.subtasksDoneCount}/{item.subtasksCount}
                  </span>
                </div>
              </div>

              <div className="rounded-lg border border-dashed border-border-strong p-3 text-xs text-fg-muted">
                <div className="mb-1.5 flex items-center gap-1.5 font-semibold text-fg-secondary">
                  <GitBranch className="h-3.5 w-3.5" />
                  Development Integration (Phase 5)
                </div>
                <p>GitHub branch linking, PR tracking, CI checks, and AI error explanation remain disabled until connected in Phases 5 and 9.</p>
              </div>
            </div>
          ) : null}

          {activeTab === 'comments' ? (
            <div className="space-y-4">
              <div className="space-y-3">
                {comments.length === 0 ? (
                  <div className="flex items-center gap-2 rounded-lg border border-dashed border-border p-6 text-sm text-fg-muted">
                    <MessageSquare className="h-4 w-4" />
                    No comments yet. Add the first internal update below.
                  </div>
                ) : (
                  comments.map((c) => (
                    <div key={c.id} className="rounded-lg border border-border bg-surface-secondary/40 p-3">
                      <div className="mb-1 flex items-center justify-between gap-2">
                        <div className="flex items-center gap-2">
                          <Avatar name={c.authorName} size="sm" />
                          <span className="text-xs font-semibold text-fg">{c.authorName}</span>
                          {c.isInternal ? <Badge tone="neutral">Internal</Badge> : null}
                        </div>
                        <span className="text-[11px] text-fg-muted">{formatRelativeTime(c.createdAt)}</span>
                      </div>
                      <p className="whitespace-pre-wrap text-sm text-fg-secondary">{c.body}</p>
                    </div>
                  ))
                )}
              </div>

              <div className="space-y-2 border-t border-border pt-3">
                <Label htmlFor="wi-comment">Add internal comment</Label>
                <Textarea
                  id="wi-comment"
                  placeholder="Share findings, reproduction steps, or review notes…"
                  value={commentBody}
                  onChange={(e) => setCommentBody(e.target.value)}
                />
                <div className="flex justify-end">
                  <Button
                    size="sm"
                    loading={commentMutation.isPending}
                    disabled={!commentBody.trim()}
                    onClick={() => commentMutation.mutate()}
                  >
                    <Send className="h-3.5 w-3.5" />
                    Post comment
                  </Button>
                </div>
              </div>
            </div>
          ) : null}

          {activeTab === 'history' ? (
            <div className="space-y-2.5">
              {history.length === 0 ? (
                <p className="text-sm text-fg-muted">No recorded status changes or revisions yet.</p>
              ) : (
                history.map((h) => (
                  <div key={h.id} className="rounded-md border border-border px-3 py-2 text-xs">
                    <div className="flex items-center justify-between gap-2">
                      <span className="font-semibold text-fg">{h.actorName}</span>
                      <span className="text-fg-muted">{formatRelativeTime(h.createdAt)}</span>
                    </div>
                    <p className="mt-0.5 text-fg-secondary">{h.summary}</p>
                    {h.fromValue || h.toValue ? (
                      <p className="mt-1 font-mono text-[11px] text-fg-muted">
                        {h.fromValue ? `${h.fromValue} → ` : ''}
                        {h.toValue}
                      </p>
                    ) : null}
                  </div>
                ))
              )}
            </div>
          ) : null}
        </div>
      )}
    </Drawer>
  );
}
