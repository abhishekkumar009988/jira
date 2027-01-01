import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import type { ReactNode } from 'react';

export type ThemeMode = 'light' | 'dark' | 'system';
export type ReducedMotionMode = 'no-preference' | 'reduce';
export type DensityMode = 'comfortable' | 'compact';

interface ThemeContextValue {
  mode: ThemeMode;
  resolvedTheme: 'light' | 'dark';
  reducedMotion: ReducedMotionMode;
  density: DensityMode;
  setMode: (mode: ThemeMode) => void;
  setReducedMotion: (rm: ReducedMotionMode) => void;
  setDensity: (d: DensityMode) => void;
}

const ThemeContext = createContext<ThemeContextValue | null>(null);

const THEME_KEY = 'projectos-theme';
const MOTION_KEY = 'projectos-reduced-motion';
const DENSITY_KEY = 'projectos-density';

function getSystemTheme(): 'light' | 'dark' {
  if (typeof window === 'undefined' || !window.matchMedia) return 'light';
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

export function ThemeProvider({ children }: { children: ReactNode }) {
  const [mode, setModeState] = useState<ThemeMode>(() => {
    try {
      const saved = localStorage.getItem(THEME_KEY);
      if (saved === 'light' || saved === 'dark' || saved === 'system') return saved;
    } catch {
      // ignore
    }
    return 'light';
  });

  const [systemTheme, setSystemTheme] = useState<'light' | 'dark'>(getSystemTheme);

  const [reducedMotion, setReducedMotionState] = useState<ReducedMotionMode>(() => {
    try {
      const saved = localStorage.getItem(MOTION_KEY);
      if (saved === 'reduce' || saved === 'no-preference') return saved;
    } catch {
      // ignore
    }
    if (typeof window !== 'undefined' && window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) {
      return 'reduce';
    }
    return 'no-preference';
  });

  const [density, setDensityState] = useState<DensityMode>(() => {
    try {
      const saved = localStorage.getItem(DENSITY_KEY);
      if (saved === 'comfortable' || saved === 'compact') return saved;
    } catch {
      // ignore
    }
    return 'comfortable';
  });

  const resolvedTheme: 'light' | 'dark' = mode === 'system' ? systemTheme : mode;

  useEffect(() => {
    if (!window.matchMedia) return;
    const mq = window.matchMedia('(prefers-color-scheme: dark)');
    const onChange = (e: MediaQueryListEvent) => setSystemTheme(e.matches ? 'dark' : 'light');
    mq.addEventListener('change', onChange);
    return () => mq.removeEventListener('change', onChange);
  }, []);

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', resolvedTheme);
    document.documentElement.setAttribute('data-reduced-motion', reducedMotion);
    document.documentElement.setAttribute('data-density', density);
  }, [resolvedTheme, reducedMotion, density]);

  const setMode = useCallback((next: ThemeMode) => {
    setModeState(next);
    try {
      localStorage.setItem(THEME_KEY, next);
    } catch {
      // ignore
    }
  }, []);

  const setReducedMotion = useCallback((next: ReducedMotionMode) => {
    setReducedMotionState(next);
    try {
      localStorage.setItem(MOTION_KEY, next);
    } catch {
      // ignore
    }
  }, []);

  const setDensity = useCallback((next: DensityMode) => {
    setDensityState(next);
    try {
      localStorage.setItem(DENSITY_KEY, next);
    } catch {
      // ignore
    }
  }, []);

  const value = useMemo(
    () => ({ mode, resolvedTheme, reducedMotion, density, setMode, setReducedMotion, setDensity }),
    [mode, resolvedTheme, reducedMotion, density, setMode, setReducedMotion, setDensity],
  );

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme(): ThemeContextValue {
  const ctx = useContext(ThemeContext);
  if (!ctx) throw new Error('useTheme must be used within ThemeProvider');
  return ctx;
}
