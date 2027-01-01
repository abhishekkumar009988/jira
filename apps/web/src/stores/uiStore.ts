import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface UIState {
  sidebarCollapsed: boolean;
  mobileSidebarOpen: boolean;
  commandPaletteOpen: boolean;
  quickCreateOpen: boolean;
  selectedWorkItemId: string | null;
  collapsedGroups: Record<string, boolean>;
  pinnedRoutes: string[];
  setSidebarCollapsed: (v: boolean) => void;
  toggleSidebar: () => void;
  setMobileSidebarOpen: (v: boolean) => void;
  setCommandPaletteOpen: (v: boolean) => void;
  setQuickCreateOpen: (v: boolean) => void;
  setSelectedWorkItemId: (id: string | null) => void;
  toggleGroup: (groupId: string) => void;
  togglePinnedRoute: (route: string) => void;
}

export const useUIStore = create<UIState>()(
  persist(
    (set) => ({
      sidebarCollapsed: false,
      mobileSidebarOpen: false,
      commandPaletteOpen: false,
      quickCreateOpen: false,
      selectedWorkItemId: null,
      collapsedGroups: {
        engineering: true,
        business: true,
        integrations: true,
      },
      pinnedRoutes: ['/', '/projects', '/boards', '/work-items'],
      setSidebarCollapsed: (v) => set({ sidebarCollapsed: v }),
      toggleSidebar: () => set((s) => ({ sidebarCollapsed: !s.sidebarCollapsed })),
      setMobileSidebarOpen: (v) => set({ mobileSidebarOpen: v }),
      setCommandPaletteOpen: (v) => set({ commandPaletteOpen: v }),
      setQuickCreateOpen: (v) => set({ quickCreateOpen: v }),
      setSelectedWorkItemId: (id) => set({ selectedWorkItemId: id }),
      toggleGroup: (groupId) =>
        set((s) => ({
          collapsedGroups: {
            ...s.collapsedGroups,
            [groupId]: !s.collapsedGroups[groupId],
          },
        })),
      togglePinnedRoute: (route) =>
        set((s) => ({
          pinnedRoutes: s.pinnedRoutes.includes(route)
            ? s.pinnedRoutes.filter((r) => r !== route)
            : [...s.pinnedRoutes, route].slice(0, 8),
        })),
    }),
    {
      name: 'projectos-ui-prefs',
      partialize: (state) => ({
        sidebarCollapsed: state.sidebarCollapsed,
        collapsedGroups: state.collapsedGroups,
        pinnedRoutes: state.pinnedRoutes,
      }),
    },
  ),
);
