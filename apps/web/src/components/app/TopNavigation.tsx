import { useState } from 'react';
import { Bell, HelpCircle, Menu, Monitor, Moon, PanelLeft, Plus, Search, Sun, Wifi, WifiOff } from 'lucide-react';
import { Link, useLocation } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/configuration/env';
import { useMe, useOrganizationMembers, useSwitchDevPersona } from '@/hooks/useWorkspace';
import { useRealtime } from '@/providers/RealtimeProvider';
import { useTheme } from '@/providers/ThemeProvider';
import { useUIStore } from '@/stores/uiStore';
import { Avatar, Badge, Button, IconButton } from '@/components/ui';
import { formatRelativeTime } from '@/utils/format';

function buildBreadcrumbs(pathname: string): Array<{ label: string; to?: string }> {
  if (pathname === '/') return [{ label: 'Overview' }];
  const parts = pathname.split('/').filter(Boolean);
  return parts.map((part, idx) => {
    const to = '/' + parts.slice(0, idx + 1).join('/');
    const label = part.replace(/-/g, ' ').replace(/\b\w/g, (m) => m.toUpperCase());
    return { label, to: idx < parts.length - 1 ? to : undefined };
  });
}

export function TopNavigation() {
  const location = useLocation();
  const qc = useQueryClient();
  const { mode, setMode } = useTheme();
  const { toggleSidebar, setMobileSidebarOpen, setCommandPaletteOpen, setQuickCreateOpen } = useUIStore();
  const { data: me } = useMe();
  const { data: members } = useOrganizationMembers(me?.organization.id);
  const { status: wsStatus } = useRealtime();
  const switchPersona = useSwitchDevPersona();

  const [notifOpen, setNotifOpen] = useState(false);
  const [userOpen, setUserOpen] = useState(false);

  const { data: notifications = [] } = useQuery({
    queryKey: ['notifications'],
    queryFn: ({ signal }) => apiClient.listNotifications(false, { signal }).then((r) => r.data),
    staleTime: 30_000,
  });

  const markRead = useMutation({
    mutationFn: (id: string) => apiClient.markNotificationRead(id),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['notifications'] }),
  });

  const unreadCount = notifications.filter((n) => !n.isRead).length;
  const crumbs = buildBreadcrumbs(location.pathname);

  const cycleTheme = () => {
    setMode(mode === 'light' ? 'dark' : mode === 'dark' ? 'system' : 'light');
  };

  return (
    <header className="sticky top-0 z-40 flex h-16 shrink-0 items-center justify-between gap-2 border-b border-border bg-surface px-3 sm:px-6">
      {/* Left: toggles + org + breadcrumbs */}
      <div className="flex min-w-0 items-center gap-2 sm:gap-3">
        <IconButton
          label="Open navigation menu"
          size="sm"
          className="lg:hidden"
          onClick={() => setMobileSidebarOpen(true)}
        >
          <Menu className="h-5 w-5" />
        </IconButton>

        <IconButton
          label="Toggle sidebar"
          size="sm"
          className="hidden lg:inline-flex"
          onClick={toggleSidebar}
        >
          <PanelLeft className="h-4 w-4" />
        </IconButton>

        <div className="hidden min-w-0 items-center gap-2 sm:flex">
          <span className="truncate text-sm font-semibold text-fg">
            {me?.organization.name ?? 'ProjectOS Demo Technologies'}
          </span>
          <span className="text-border-strong">/</span>
          <nav aria-label="Breadcrumb" className="flex min-w-0 items-center gap-1.5 text-sm">
            {crumbs.map((c, i) => (
              <span key={c.label + i} className="flex items-center gap-1.5 truncate">
                {i > 0 ? <span className="text-fg-muted">/</span> : null}
                {c.to ? (
                  <Link to={c.to} className="truncate text-fg-muted hover:text-fg">
                    {c.label}
                  </Link>
                ) : (
                  <span className="truncate font-medium text-fg">{c.label}</span>
                )}
              </span>
            ))}
          </nav>
        </div>
      </div>

      {/* Right: search + create + ws + notifications + theme + user */}
      <div className="flex shrink-0 items-center gap-1.5 sm:gap-2">
        <button
          type="button"
          onClick={() => setCommandPaletteOpen(true)}
          aria-label="Open global search and command palette"
          className="flex h-9 items-center gap-2 rounded-md border border-border-input bg-[var(--bg-input)] px-2.5 text-sm text-fg-muted transition-colors hover:border-border-strong hover:text-fg sm:w-52 lg:w-64"
        >
          <Search className="h-4 w-4 shrink-0" aria-hidden="true" />
          <span className="hidden flex-1 truncate text-left sm:inline">Search or jump…</span>
          <kbd className="hidden rounded border border-border bg-surface-secondary px-1.5 py-0.5 font-mono text-[10px] text-fg-muted sm:inline">
            Ctrl K
          </kbd>
        </button>

        <Button size="sm" onClick={() => setQuickCreateOpen(true)} className="h-9">
          <Plus className="h-4 w-4" aria-hidden="true" />
          <span className="hidden sm:inline">Create</span>
        </Button>

        <span
          title={`Real-time WebSocket: ${wsStatus}`}
          className="hidden items-center gap-1 rounded-full border border-border px-2 py-1 text-[11px] text-fg-muted md:inline-flex"
        >
          {wsStatus === 'connected' ? (
            <Wifi className="h-3 w-3 text-success" aria-hidden="true" />
          ) : (
            <WifiOff className="h-3 w-3 text-warning" aria-hidden="true" />
          )}
          <span className="capitalize">{wsStatus}</span>
        </span>

        {/* Notifications popover */}
        <div className="relative">
          <IconButton
            label={`Notifications (${unreadCount} unread)`}
            size="sm"
            onClick={() => {
              setNotifOpen((v) => !v);
              setUserOpen(false);
            }}
          >
            <span className="relative">
              <Bell className="h-4 w-4" />
              {unreadCount > 0 ? (
                <span className="absolute -right-1.5 -top-1.5 flex h-4 min-w-[16px] items-center justify-center rounded-full bg-critical px-1 text-[10px] font-semibold text-white tabular-nums">
                  {unreadCount}
                </span>
              ) : null}
            </span>
          </IconButton>

          {notifOpen ? (
            <div
              role="region"
              aria-label="Recent notifications"
              className="absolute right-0 mt-2 w-80 max-w-[90vw] rounded-lg border border-border bg-surface p-2 shadow-lg"
            >
              <div className="flex items-center justify-between px-2 py-1.5">
                <p className="text-sm font-semibold text-fg">Notifications</p>
                <Link
                  to="/notifications"
                  onClick={() => setNotifOpen(false)}
                  className="text-xs font-medium text-primary hover:underline"
                >
                  View all
                </Link>
              </div>
              <div className="scroll-thin max-h-72 space-y-1 overflow-y-auto">
                {notifications.length === 0 ? (
                  <p className="p-4 text-center text-xs text-fg-muted">No notifications yet.</p>
                ) : (
                  notifications.slice(0, 6).map((n) => (
                    <button
                      key={n.id}
                      type="button"
                      onClick={() => {
                        if (!n.isRead) markRead.mutate(n.id);
                      }}
                      className="w-full rounded-md px-2.5 py-2 text-left transition-colors hover:bg-surface-hover"
                    >
                      <div className="flex items-start justify-between gap-2">
                        <p className="text-xs font-semibold text-fg">{n.title}</p>
                        {!n.isRead ? <span className="mt-1 h-2 w-2 shrink-0 rounded-full bg-primary" /> : null}
                      </div>
                      <p className="mt-0.5 line-clamp-2 text-xs text-fg-muted">{n.body}</p>
                      <p className="mt-1 text-[10px] text-fg-muted">{formatRelativeTime(n.createdAt)}</p>
                    </button>
                  ))
                )}
              </div>
            </div>
          ) : null}
        </div>

        <Link to="/help" aria-label="Help center" className="hidden sm:inline-flex">
          <IconButton label="Help center" size="sm">
            <HelpCircle className="h-4 w-4" />
          </IconButton>
        </Link>

        <IconButton
          label={`Theme: ${mode} (click to cycle)`}
          size="sm"
          onClick={cycleTheme}
        >
          {mode === 'light' ? <Sun className="h-4 w-4" /> : mode === 'dark' ? <Moon className="h-4 w-4" /> : <Monitor className="h-4 w-4" />}
        </IconButton>

        {/* User menu + Dev persona switcher */}
        <div className="relative">
          <button
            type="button"
            aria-label="User menu"
            onClick={() => {
              setUserOpen((v) => !v);
              setNotifOpen(false);
            }}
            className="flex items-center gap-2 rounded-md px-1.5 py-1 hover:bg-surface-hover"
          >
            <Avatar name={me?.user.displayName ?? 'Owner'} size="sm" />
            <span className="hidden max-w-[120px] truncate text-xs font-medium text-fg xl:inline">
              {me?.user.displayName ?? 'Loading…'}
            </span>
          </button>

          {userOpen ? (
            <div className="absolute right-0 mt-2 w-72 rounded-lg border border-border bg-surface p-2 shadow-lg">
              <div className="border-b border-border px-2.5 pb-2.5 pt-1">
                <p className="text-sm font-semibold text-fg">{me?.user.displayName}</p>
                <p className="truncate text-xs text-fg-muted">{me?.user.email}</p>
                <div className="mt-1.5 flex items-center gap-1.5">
                  <Badge tone="primary">{me?.roleName ?? 'Owner'}</Badge>
                  {me?.devMode ? <Badge tone="warning">Dev Persona</Badge> : null}
                </div>
              </div>

              {me?.devMode && members && members.length > 0 ? (
                <div className="border-b border-border py-2">
                  <p className="px-2.5 pb-1 text-[11px] font-semibold uppercase tracking-wider text-fg-muted">
                    Preview Role (Dev Only)
                  </p>
                  <div className="scroll-thin max-h-48 overflow-y-auto">
                    {members.map((m) => (
                      <button
                        key={m.user.id}
                        type="button"
                        onClick={() => {
                          switchPersona(m.user.id);
                          setUserOpen(false);
                        }}
                        className="flex w-full items-center justify-between rounded-md px-2.5 py-1.5 text-left text-xs hover:bg-surface-hover"
                      >
                        <span className="truncate font-medium text-fg">{m.user.displayName}</span>
                        <span className="ml-2 shrink-0 text-[10px] text-fg-muted">{m.roleName}</span>
                      </button>
                    ))}
                  </div>
                </div>
              ) : null}

              <div className="pt-1.5">
                <Link
                  to="/settings/profile"
                  onClick={() => setUserOpen(false)}
                  className="block rounded-md px-2.5 py-1.5 text-xs font-medium text-fg hover:bg-surface-hover"
                >
                  Personal Settings
                </Link>
                <Link
                  to="/settings/security"
                  onClick={() => setUserOpen(false)}
                  className="block rounded-md px-2.5 py-1.5 text-xs font-medium text-fg hover:bg-surface-hover"
                >
                  Security &amp; MFA
                </Link>
                <Link
                  to="/organizations/choose"
                  onClick={() => setUserOpen(false)}
                  className="block rounded-md px-2.5 py-1.5 text-xs font-medium text-fg hover:bg-surface-hover"
                >
                  Switch Organization
                </Link>
                <Link
                  to="/admin/diagnostics"
                  onClick={() => setUserOpen(false)}
                  className="block rounded-md px-2.5 py-1.5 text-xs font-medium text-fg hover:bg-surface-hover"
                >
                  System Diagnostics
                </Link>
                <Link
                  to="/login"
                  onClick={() => setUserOpen(false)}
                  className="block rounded-md px-2.5 py-1.5 text-xs font-medium text-primary hover:bg-surface-hover"
                >
                  Sign In / Switch Account
                </Link>
              </div>
            </div>
          ) : null}
        </div>
      </div>
    </header>
  );
}
