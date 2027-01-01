import { ChevronDown, ChevronRight, Pin, X } from 'lucide-react';
import { NavLink } from 'react-router-dom';
import { cn } from '@projectos/ui';
import { canAccessCapability, navigationGroups } from '@/configuration/navigation';
import { useUIStore } from '@/stores/uiStore';
import { useMe } from '@/hooks/useWorkspace';

export function Sidebar() {
  const {
    sidebarCollapsed,
    mobileSidebarOpen,
    setMobileSidebarOpen,
    collapsedGroups,
    toggleGroup,
    pinnedRoutes,
    togglePinnedRoute,
  } = useUIStore();
  const { data: me } = useMe();
  const capabilities = me?.capabilities ?? ['*'];

  const allItems = navigationGroups.flatMap((g) => g.items);
  const pinnedItems = allItems.filter((it) => pinnedRoutes.includes(it.to) && canAccessCapability(capabilities, it.capability));

  const renderContent = (isMobile: boolean) => {
    const compact = !isMobile && sidebarCollapsed;
    return (
      <div className="flex h-full flex-col bg-sidebar text-sidebar-fg">
        {/* Brand Header */}
        <div className="flex h-16 shrink-0 items-center justify-between border-b border-sidebar-border px-4">
          <NavLink
            to="/"
            onClick={() => setMobileSidebarOpen(false)}
            className="flex items-center gap-2.5 overflow-hidden"
          >
            <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-primary text-sm font-bold text-white">
              P
            </div>
            {!compact ? (
              <div className="min-w-0">
                <p className="truncate text-sm font-semibold text-white">ProjectOS</p>
                <p className="truncate text-[11px] text-sidebar-muted">Phase 2 Dev Build</p>
              </div>
            ) : null}
          </NavLink>
          {isMobile ? (
            <button
              type="button"
              aria-label="Close navigation menu"
              onClick={() => setMobileSidebarOpen(false)}
              className="rounded-md p-1.5 text-sidebar-muted hover:bg-sidebar-hover-bg hover:text-white"
            >
              <X className="h-4 w-4" />
            </button>
          ) : null}
        </div>

        {/* Navigation groups */}
        <nav aria-label="Main navigation" className="scroll-thin flex-1 overflow-y-auto px-2 py-3">
          {!compact && pinnedItems.length > 0 ? (
            <div className="mb-3">
              <p className="px-2.5 pb-1 text-[11px] font-semibold uppercase tracking-wider text-sidebar-muted">
                Pinned
              </p>
              <ul className="space-y-0.5">
                {pinnedItems.map((item) => {
                  const Icon = item.icon;
                  return (
                    <li key={`pin-${item.to}`}>
                      <NavLink
                        to={item.to}
                        end={item.to === '/'}
                        onClick={() => setMobileSidebarOpen(false)}
                        className={({ isActive }) =>
                          cn(
                            'flex items-center gap-2.5 rounded-md px-2.5 py-1.5 text-[13px] font-medium transition-colors',
                            isActive
                              ? 'bg-sidebar-active-bg text-white'
                              : 'text-sidebar-fg hover:bg-sidebar-hover-bg hover:text-white',
                          )
                        }
                      >
                        <Icon className="h-4 w-4 shrink-0" aria-hidden="true" />
                        <span className="truncate">{item.label}</span>
                      </NavLink>
                    </li>
                  );
                })}
              </ul>
            </div>
          ) : null}

          {navigationGroups.map((group) => {
            const visibleItems = group.items.filter((it) => canAccessCapability(capabilities, it.capability));
            if (visibleItems.length === 0) return null;
            const isCollapsedGroup = !compact && Boolean(collapsedGroups[group.id]);

            return (
              <div key={group.id} className="mb-2">
                {!compact ? (
                  <button
                    type="button"
                    aria-expanded={!isCollapsedGroup}
                    onClick={() => toggleGroup(group.id)}
                    className="flex w-full items-center justify-between rounded-md px-2.5 py-1.5 text-[11px] font-semibold uppercase tracking-wider text-sidebar-muted hover:text-white"
                  >
                    <span>{group.label}</span>
                    {isCollapsedGroup ? <ChevronRight className="h-3.5 w-3.5" /> : <ChevronDown className="h-3.5 w-3.5" />}
                  </button>
                ) : null}

                {!isCollapsedGroup ? (
                  <ul className="mt-0.5 space-y-0.5">
                    {visibleItems.map((item) => {
                      const Icon = item.icon;
                      const isPinned = pinnedRoutes.includes(item.to);
                      return (
                        <li key={item.to} className="group flex items-center">
                          <NavLink
                            to={item.to}
                            end={item.to === '/'}
                            title={compact ? item.label : undefined}
                            onClick={() => setMobileSidebarOpen(false)}
                            className={({ isActive }) =>
                              cn(
                                'flex flex-1 items-center rounded-md text-[13px] font-medium transition-colors',
                                compact ? 'justify-center p-2' : 'gap-2.5 px-2.5 py-1.5',
                                isActive
                                  ? 'bg-sidebar-active-bg text-white'
                                  : 'text-sidebar-fg hover:bg-sidebar-hover-bg hover:text-white',
                              )
                            }
                          >
                            <Icon className="h-4 w-4 shrink-0" aria-hidden="true" />
                            {!compact ? (
                              <>
                                <span className="flex-1 truncate">{item.label}</span>
                                {item.badge && item.badge !== 'Live' ? (
                                  <span className="rounded bg-white/10 px-1.5 py-0.5 text-[10px] font-medium text-sidebar-fg">
                                    {item.badge}
                                  </span>
                                ) : null}
                              </>
                            ) : null}
                          </NavLink>
                          {!compact ? (
                            <button
                              type="button"
                              aria-label={isPinned ? `Unpin ${item.label}` : `Pin ${item.label}`}
                              onClick={() => togglePinnedRoute(item.to)}
                              className={cn(
                                'ml-0.5 hidden rounded p-1 text-sidebar-muted hover:bg-sidebar-hover-bg hover:text-white group-hover:inline-flex',
                                isPinned && 'inline-flex text-amber-300',
                              )}
                            >
                              <Pin className="h-3 w-3" />
                            </button>
                          ) : null}
                        </li>
                      );
                    })}
                  </ul>
                ) : null}
              </div>
            );
          })}
        </nav>

        {/* Footer */}
        <div className="shrink-0 border-t border-sidebar-border px-3 py-2.5 text-[11px] text-sidebar-muted">
          {compact ? (
            <div className="text-center">v0.2</div>
          ) : (
            <div className="flex items-center justify-between">
              <span>ProjectOS v0.2</span>
              <span className="rounded bg-white/10 px-1.5 py-0.5 text-[10px] uppercase">Dev</span>
            </div>
          )}
        </div>
      </div>
    );
  };

  return (
    <>
      {/* Desktop persistent sidebar */}
      <aside
        className={cn(
          'hidden shrink-0 border-r border-sidebar-border transition-[width] duration-200 lg:block',
          sidebarCollapsed ? 'w-[72px]' : 'w-[248px]',
        )}
      >
        <div className="sticky top-0 h-screen">{renderContent(false)}</div>
      </aside>

      {/* Mobile slide-over drawer */}
      {mobileSidebarOpen ? (
        <div className="fixed inset-0 z-[75] flex lg:hidden" role="dialog" aria-modal="true" aria-label="Navigation menu">
          <div className="fixed inset-0 bg-[var(--backdrop-bg)]" onClick={() => setMobileSidebarOpen(false)} />
          <div className="relative z-10 h-full w-[272px] max-w-[85vw]">{renderContent(true)}</div>
        </div>
      ) : null}
    </>
  );
}
