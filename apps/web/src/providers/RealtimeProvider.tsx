import { createContext, useContext, useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import type { RealtimeEvent } from '@projectos/shared-types';
import { getWebSocketUrl } from '@/configuration/env';

export type RealtimeConnectionStatus = 'connecting' | 'connected' | 'reconnecting' | 'degraded' | 'offline' | 'disconnected';

interface RealtimeContextValue {
  status: RealtimeConnectionStatus;
  lastEvent: RealtimeEvent | null;
}

const RealtimeContext = createContext<RealtimeContextValue>({
  status: 'disconnected',
  lastEvent: null,
});

const MAX_SEEN_IDS = 256;

export function RealtimeProvider({ children }: { children: ReactNode }) {
  const qc = useQueryClient();
  const [status, setStatus] = useState<RealtimeConnectionStatus>('connecting');
  const [lastEvent, setLastEvent] = useState<RealtimeEvent | null>(null);

  useEffect(() => {
    let closed = false;
    let ws: WebSocket | null = null;
    let retryTimer: number | undefined;
    let attempt = 0;
    let wasConnected = false;
    const seenIds = new Set<string>();
    const seenOrder: string[] = [];

    const reconcileAll = () => {
      void qc.invalidateQueries({ queryKey: ['projects'] });
      void qc.invalidateQueries({ queryKey: ['work-items'] });
      void qc.invalidateQueries({ queryKey: ['boards'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
      void qc.invalidateQueries({ queryKey: ['notifications'] });
    };

    const connect = () => {
      if (closed) return;
      if (!navigator.onLine) {
        setStatus('offline');
        return;
      }
      setStatus(wasConnected ? 'reconnecting' : 'connecting');
      try {
        ws = new WebSocket(getWebSocketUrl());
      } catch {
        setStatus('disconnected');
        return;
      }

      ws.onopen = () => {
        const isReconnect = wasConnected;
        wasConnected = true;
        attempt = 0;
        setStatus('connected');
        // Reconcile authoritative state from PostgreSQL after any disconnect so missed events are recovered.
        if (isReconnect) {
          reconcileAll();
        }
      };

      ws.onmessage = (evt) => {
        try {
          const parsed = JSON.parse(String(evt.data)) as RealtimeEvent & { id?: string };
          if (parsed.id) {
            if (seenIds.has(parsed.id)) {
              return;
            }
            if (seenOrder.length >= MAX_SEEN_IDS) {
              const oldest = seenOrder.shift();
              if (oldest) seenIds.delete(oldest);
            }
            seenIds.add(parsed.id);
            seenOrder.push(parsed.id);
          }

          setLastEvent(parsed);
          if (parsed.type.startsWith('project.')) {
            void qc.invalidateQueries({ queryKey: ['projects'] });
            void qc.invalidateQueries({ queryKey: ['dashboard'] });
          } else if (parsed.type.startsWith('work_item.') || parsed.type.startsWith('comment.')) {
            void qc.invalidateQueries({ queryKey: ['work-items'] });
            void qc.invalidateQueries({ queryKey: ['boards'] });
            void qc.invalidateQueries({ queryKey: ['dashboard'] });
            if (parsed.entityId) {
              void qc.invalidateQueries({ queryKey: ['work-item', parsed.entityId] });
              void qc.invalidateQueries({ queryKey: ['comments', parsed.entityId] });
              void qc.invalidateQueries({ queryKey: ['history', parsed.entityId] });
            }
          } else if (parsed.type.startsWith('notification.')) {
            void qc.invalidateQueries({ queryKey: ['notifications'] });
          } else if (parsed.type.startsWith('member.') || parsed.type.startsWith('role.')) {
            void qc.invalidateQueries({ queryKey: ['employees'] });
            void qc.invalidateQueries({ queryKey: ['dashboard'] });
          }
        } catch {
          // ignore malformed messages
        }
      };

      ws.onerror = () => {
        setStatus(wasConnected ? 'degraded' : 'disconnected');
      };

      ws.onclose = () => {
        if (closed) return;
        setStatus(navigator.onLine ? (wasConnected ? 'reconnecting' : 'disconnected') : 'offline');
        attempt = Math.min(attempt + 1, 5);
        retryTimer = window.setTimeout(connect, Math.min(500 * Math.pow(2, attempt - 1), 5000));
      };
    };

    const onOnline = () => {
      if (retryTimer) window.clearTimeout(retryTimer);
      attempt = 0;
      connect();
    };
    const onOffline = () => {
      setStatus('offline');
    };
    window.addEventListener('online', onOnline);
    window.addEventListener('offline', onOffline);

    connect();

    return () => {
      closed = true;
      window.removeEventListener('online', onOnline);
      window.removeEventListener('offline', onOffline);
      if (retryTimer) window.clearTimeout(retryTimer);
      ws?.close();
    };
  }, [qc]);

  return <RealtimeContext.Provider value={{ status, lastEvent }}>{children}</RealtimeContext.Provider>;
}

export function useRealtime() {
  return useContext(RealtimeContext);
}
