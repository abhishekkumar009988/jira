import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { FolderKanban, ListTodo, Plus, Search, User } from 'lucide-react';
import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/configuration/env';
import { navigationGroups } from '@/configuration/navigation';
import { useUIStore } from '@/stores/uiStore';
import { Badge, Modal } from '@/components/ui';

export function CommandPalette() {
  const navigate = useNavigate();
  const { commandPaletteOpen, setCommandPaletteOpen, setQuickCreateOpen, setSelectedWorkItemId } = useUIStore();
  const [rawQuery, setRawQuery] = useState('');
  const [debouncedQuery, setDebouncedQuery] = useState('');

  useEffect(() => {
    const t = window.setTimeout(() => setDebouncedQuery(rawQuery.trim()), 180);
    return () => window.clearTimeout(t);
  }, [rawQuery]);

  useEffect(() => {
    if (!commandPaletteOpen) {
      setRawQuery('');
      setDebouncedQuery('');
    }
  }, [commandPaletteOpen]);

  const { data: searchRes, isFetching } = useQuery({
    queryKey: ['global-search', debouncedQuery],
    queryFn: ({ signal }) => apiClient.search(debouncedQuery, { signal }).then((r) => r.data),
    enabled: commandPaletteOpen && debouncedQuery.length >= 2,
  });

  const navMatches = navigationGroups
    .flatMap((g) => g.items)
    .filter((it) => !debouncedQuery || it.label.toLowerCase().includes(debouncedQuery.toLowerCase()))
    .slice(0, 8);

  const go = (to: string) => {
    setCommandPaletteOpen(false);
    navigate(to);
  };

  return (
    <Modal
      open={commandPaletteOpen}
      onClose={() => setCommandPaletteOpen(false)}
      title="Command Palette"
      description="Search projects, task keys, people, or jump to any page."
      maxWidth="max-w-2xl"
    >
      <div className="relative mb-4">
        <Search className="pointer-events-none absolute left-3 top-3 h-4 w-4 text-fg-muted" />
        <input
          autoFocus
          value={rawQuery}
          onChange={(e) => setRawQuery(e.target.value)}
          placeholder="Type STAR-501, Plantit, or a page name…"
          aria-label="Search projects, tasks, users, and pages"
          className="h-10 w-full rounded-md border border-border-input bg-[var(--bg-input)] pl-9 pr-3 text-sm text-fg placeholder:text-fg-muted"
        />
      </div>

      {isFetching ? <p className="mb-3 text-xs text-fg-muted">Searching workspace…</p> : null}

      {/* Quick action */}
      <div className="mb-4">
        <p className="mb-1.5 text-[11px] font-semibold uppercase tracking-wider text-fg-muted">Quick Actions</p>
        <button
          type="button"
          onClick={() => {
            setCommandPaletteOpen(false);
            setQuickCreateOpen(true);
          }}
          className="flex w-full items-center gap-2.5 rounded-md px-3 py-2 text-sm font-medium text-fg hover:bg-surface-hover"
        >
          <Plus className="h-4 w-4 text-primary" />
          Create new work item or task
          <kbd className="ml-auto rounded border border-border bg-surface-secondary px-1.5 py-0.5 font-mono text-[10px] text-fg-muted">C</kbd>
        </button>
      </div>

      {/* Work item results */}
      {searchRes && searchRes.workItems.length > 0 ? (
        <div className="mb-4">
          <p className="mb-1.5 text-[11px] font-semibold uppercase tracking-wider text-fg-muted">Work Items</p>
          <div className="space-y-1">
            {searchRes.workItems.map((wi) => (
              <button
                key={wi.id}
                type="button"
                onClick={() => {
                  setCommandPaletteOpen(false);
                  setSelectedWorkItemId(wi.id);
                }}
                className="flex w-full items-center justify-between gap-2 rounded-md px-3 py-2 text-left text-sm hover:bg-surface-hover"
              >
                <span className="flex min-w-0 items-center gap-2">
                  <ListTodo className="h-4 w-4 shrink-0 text-primary" />
                  <span className="font-mono text-xs font-semibold text-primary">{wi.key}</span>
                  <span className="truncate text-fg">{wi.summary}</span>
                </span>
                <Badge tone="neutral">{wi.statusName}</Badge>
              </button>
            ))}
          </div>
        </div>
      ) : null}

      {/* Project results */}
      {searchRes && searchRes.projects.length > 0 ? (
        <div className="mb-4">
          <p className="mb-1.5 text-[11px] font-semibold uppercase tracking-wider text-fg-muted">Projects</p>
          <div className="space-y-1">
            {searchRes.projects.map((p) => (
              <button
                key={p.id}
                type="button"
                onClick={() => go(`/projects/${p.id}`)}
                className="flex w-full items-center gap-2.5 rounded-md px-3 py-2 text-left text-sm hover:bg-surface-hover"
              >
                <FolderKanban className="h-4 w-4 text-success" />
                <span className="font-mono text-xs font-semibold text-fg-muted">{p.key}</span>
                <span className="truncate text-fg">{p.name}</span>
              </button>
            ))}
          </div>
        </div>
      ) : null}

      {/* User results */}
      {searchRes && searchRes.users.length > 0 ? (
        <div className="mb-4">
          <p className="mb-1.5 text-[11px] font-semibold uppercase tracking-wider text-fg-muted">People</p>
          <div className="space-y-1">
            {searchRes.users.map((u) => (
              <div key={u.id} className="flex items-center justify-between rounded-md px-3 py-2 text-sm">
                <span className="flex items-center gap-2">
                  <User className="h-4 w-4 text-fg-muted" />
                  <span className="font-medium text-fg">{u.displayName}</span>
                  <span className="text-xs text-fg-muted">{u.email}</span>
                </span>
                <Badge tone="neutral">{u.roleName}</Badge>
              </div>
            ))}
          </div>
        </div>
      ) : null}

      {/* Pages */}
      <div>
        <p className="mb-1.5 text-[11px] font-semibold uppercase tracking-wider text-fg-muted">Navigation</p>
        <div className="grid gap-1 sm:grid-cols-2">
          {navMatches.map((item) => {
            const Icon = item.icon;
            return (
              <button
                key={item.to}
                type="button"
                onClick={() => go(item.to)}
                className="flex items-center gap-2 rounded-md px-3 py-2 text-left text-sm text-fg hover:bg-surface-hover"
              >
                <Icon className="h-4 w-4 shrink-0 text-fg-muted" />
                <span className="truncate">{item.label}</span>
              </button>
            );
          })}
        </div>
      </div>
    </Modal>
  );
}
