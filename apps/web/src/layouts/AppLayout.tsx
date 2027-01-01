import { useEffect } from 'react';
import { Outlet } from 'react-router-dom';
import { AlertTriangle } from 'lucide-react';
import { useUIStore } from '@/stores/uiStore';
import { useMe } from '@/hooks/useWorkspace';
import { Sidebar } from '@/components/app/Sidebar';
import { TopNavigation } from '@/components/app/TopNavigation';
import { CommandPalette } from '@/components/app/CommandPalette';
import { QuickCreateModal } from '@/components/app/QuickCreateModal';
import { TaskDetailsPanel } from '@/components/app/TaskDetailsPanel';
import { ErrorBoundary } from '@/components/app/ErrorBoundary';
import { isEditableElement } from '@/utils/format';

export function AppLayout() {
  const { setCommandPaletteOpen, setQuickCreateOpen, setSelectedWorkItemId, commandPaletteOpen, quickCreateOpen, selectedWorkItemId } = useUIStore();
  const { data: me } = useMe();

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setCommandPaletteOpen(!commandPaletteOpen);
        return;
      }
      if (e.key === 'Escape') {
        if (quickCreateOpen) setQuickCreateOpen(false);
        else if (commandPaletteOpen) setCommandPaletteOpen(false);
        else if (selectedWorkItemId) setSelectedWorkItemId(null);
        return;
      }
      if (isEditableElement(e.target) || e.ctrlKey || e.metaKey || e.altKey) return;
      if (e.key.toLowerCase() === 'c') {
        e.preventDefault();
        setQuickCreateOpen(true);
      } else if (e.key === '/') {
        e.preventDefault();
        setCommandPaletteOpen(true);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [commandPaletteOpen, quickCreateOpen, selectedWorkItemId, setCommandPaletteOpen, setQuickCreateOpen, setSelectedWorkItemId]);

  return (
    <div className="flex min-h-screen w-full bg-app text-fg">
      <a href="#main-content" className="skip-link">
        Skip to main content
      </a>

      <Sidebar />

      <div className="flex min-w-0 flex-1 flex-col">
        {me?.devMode ? (
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-warning/30 bg-warning-soft px-4 py-1.5 text-xs text-warning-fg">
            <span className="inline-flex items-center gap-1.5 font-medium">
              <AlertTriangle className="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
              Development Workspace — Synthetic data persisted in local PostgreSQL. Real auth &amp; SSO land in Phase 3; AI provider is disabled.
            </span>
            <span className="font-mono text-[11px] opacity-80">ENV: {me.environment}</span>
          </div>
        ) : null}

        <TopNavigation />

        <main id="main-content" className="flex-1 p-4 sm:p-6 2xl:p-8">
          <ErrorBoundary>
            <Outlet />
          </ErrorBoundary>
        </main>
      </div>

      <CommandPalette />
      <QuickCreateModal />
      <TaskDetailsPanel />
    </div>
  );
}
