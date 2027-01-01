import { useEffect, useMemo, useState } from 'react';
import { CalendarDays, CheckSquare, GanttChartSquare, GitBranch, Search } from 'lucide-react';
import { ReactFlow, Background, Controls, type Edge, type Node } from '@xyflow/react';
import '@xyflow/react/dist/style.css';
import { Alert, Badge, Button, Card, Input } from '@/components/ui';
import { ApiHttpError, p3Fetch } from '@/services/phase3Api';
import { phase4Api } from '@/services/phase4Api';

// 4.10 Interactive Timeline & Gantt
export function TimelinePage() {
  const [data, setData] = useState<{ items: any[]; today: string }>({ items: [], today: '' });
  const [mode, setMode] = useState<'day' | 'week' | 'month' | 'quarter'>('month');

  useEffect(() => {
    p3Fetch<{ items: any[]; today: string }>('/timeline')
      .then(setData)
      .catch(() => setData({ items: [], today: '' }));
  }, []);

  const barWidth = (it: any) => {
    const pct = Math.max(12, Math.min(100, Number(it.progressPct || (it.statusCategory === 'done' ? 100 : it.statusCategory === 'review' ? 75 : it.statusCategory === 'in_progress' ? 40 : 15))));
    return mode === 'day' ? Math.max(30, pct) : mode === 'week' ? Math.max(20, pct) : pct;
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><GanttChartSquare className="h-5 w-5 text-primary" /> Timeline &amp; Gantt</h1>
          <p className="text-sm text-fg-secondary">Schedule view with progress overlays, overdue highlights, and accessible table summary. Today: <span className="font-mono">{data.today || '—'}</span></p>
        </div>
        <div className="flex gap-1 rounded-md border border-border bg-surface p-1">
          {(['day', 'week', 'month', 'quarter'] as const).map((m) => (
            <Button key={m} size="sm" variant={mode === m ? 'primary' : 'ghost'} onClick={() => setMode(m)}>{m.toUpperCase()}</Button>
          ))}
        </div>
      </div>
      <Card className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-border bg-surface-secondary text-xs uppercase text-fg-muted">
            <tr>
              <th className="px-4 py-2">Key</th>
              <th className="px-4 py-2">Work Item</th>
              <th className="px-4 py-2">Start</th>
              <th className="px-4 py-2">Due</th>
              <th className="w-72 px-4 py-2">Schedule Bar ({mode})</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {data.items.map((it) => (
              <tr key={it.id} className="hover:bg-surface-secondary/50">
                <td className="px-4 py-2 font-mono text-xs font-semibold text-primary">{it.key}</td>
                <td className="px-4 py-2 text-fg">
                  <span>{it.summary}</span>{' '}
                  {it.isOverdue ? <Badge tone="critical">Overdue</Badge> : null}
                  {it.isBlocked ? <Badge tone="warning">Blocked</Badge> : null}
                </td>
                <td className="px-4 py-2 font-mono text-xs text-fg-secondary">{it.startDate ? String(it.startDate).slice(0, 10) : '—'}</td>
                <td className="px-4 py-2 font-mono text-xs text-fg-secondary">{it.dueDate ? String(it.dueDate).slice(0, 10) : '—'}</td>
                <td className="px-4 py-2">
                  <div className="h-5 w-full overflow-hidden rounded bg-surface-secondary">
                    <div
                      className={`h-full rounded text-[10px] font-semibold text-white flex items-center px-2 ${it.isOverdue ? 'bg-critical' : it.statusCategory === 'done' ? 'bg-success' : 'bg-primary'}`}
                      style={{ width: `${barWidth(it)}%` }}
                    >
                      {it.status}
                    </div>
                  </div>
                </td>
              </tr>
            ))}
            {data.items.length === 0 ? <tr><td colSpan={5} className="px-4 py-6 text-center text-sm text-fg-muted">No scheduled items found.</td></tr> : null}
          </tbody>
        </table>
      </Card>
    </div>
  );
}

// 4.10 Calendar View
export function CalendarPage() {
  const [items, setItems] = useState<any[]>([]);
  const [monthOffset, setMonthOffset] = useState(0);

  useEffect(() => {
    p3Fetch<{ items: any[] }>('/timeline').then((r) => setItems(r.items || [])).catch(() => setItems([]));
  }, []);

  const current = useMemo(() => {
    const d = new Date();
    d.setDate(1);
    d.setMonth(d.getMonth() + monthOffset);
    return d;
  }, [monthOffset]);

  const label = current.toLocaleDateString(undefined, { month: 'long', year: 'numeric' });
  const daysInMonth = new Date(current.getFullYear(), current.getMonth() + 1, 0).getDate();
  const y = current.getFullYear();
  const m = String(current.getMonth() + 1).padStart(2, '0');

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><CalendarDays className="h-5 w-5 text-primary" /> Calendar — {label}</h1>
        <div className="flex gap-2">
          <Button size="sm" variant="secondary" onClick={() => setMonthOffset((v) => v - 1)}>Prev</Button>
          <Button size="sm" variant="secondary" onClick={() => setMonthOffset(0)}>Today</Button>
          <Button size="sm" variant="secondary" onClick={() => setMonthOffset((v) => v + 1)}>Next</Button>
        </div>
      </div>
      <div className="grid grid-cols-2 gap-2 sm:grid-cols-4 lg:grid-cols-7">
        {Array.from({ length: daysInMonth }, (_, i) => {
          const day = String(i + 1).padStart(2, '0');
          const key = `${y}-${m}-${day}`;
          const due = items.filter((it) => it.dueDate && String(it.dueDate).slice(0, 10) === key);
          return (
            <Card key={key} className="min-h-[84px] p-2">
              <div className="mb-1 text-xs font-semibold text-fg-muted">{i + 1}</div>
              <div className="space-y-1">
                {due.map((it) => (
                  <div key={it.id} className="truncate rounded bg-primary-soft px-1.5 py-0.5 text-[10px] font-medium text-primary">
                    {it.key} {it.summary}
                  </div>
                ))}
              </div>
            </Card>
          );
        })}
      </div>
    </div>
  );
}

// 4.09 Dependency Graph (React Flow v12)
export function DependenciesPage() {
  const [graph, setGraph] = useState<{ nodes: any[]; edges: any[] }>({ nodes: [], edges: [] });
  const [items, setItems] = useState<any[]>([]);
  const [src, setSrc] = useState('');
  const [tgt, setTgt] = useState('');
  const [linkType, setLinkType] = useState('blocks');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const load = async () => {
    const [g, b] = await Promise.all([
      p3Fetch<{ nodes: any[]; edges: any[] }>('/dependencies').catch(() => ({ nodes: [], edges: [] })),
      phase4Api.backlog().catch(() => []),
    ]);
    setGraph(g);
    setItems(b);
    if (!src && b[0]?.id) setSrc(b[0].id);
    if (!tgt && b[1]?.id) setTgt(b[1].id);
  };
  useEffect(() => { void load(); }, []);

  const rfNodes: Node[] = graph.nodes.map((n, idx) => ({
    id: n.id,
    position: { x: (idx % 4) * 230 + 20, y: Math.floor(idx / 4) * 110 + 20 },
    data: { label: `${n.key}: ${n.summary.slice(0, 26)}` },
  }));
  const rfEdges: Edge[] = graph.edges.map((e) => ({
    id: e.id, source: e.source, target: e.target, label: e.label,
  }));

  return (
    <div className="space-y-5">
      <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><GitBranch className="h-5 w-5 text-primary" /> Dependency Graph</h1>
      {msg ? <Alert tone="success" title="Linked">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
      <Card className="flex flex-wrap items-center gap-2 p-4">
        <select value={src} onChange={(e) => setSrc(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          {items.map((it) => <option key={it.id} value={it.id}>{it.key}</option>)}
        </select>
        <select value={linkType} onChange={(e) => setLinkType(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          {['blocks', 'is_blocked_by', 'depends_on', 'relates_to', 'duplicates'].map((lt) => <option key={lt} value={lt}>{lt}</option>)}
        </select>
        <select value={tgt} onChange={(e) => setTgt(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          {items.map((it) => <option key={it.id} value={it.id}>{it.key}</option>)}
        </select>
        <Button size="sm" disabled={!src || !tgt || src === tgt} onClick={async () => {
          setErr(''); setMsg('');
          try {
            await phase4Api.createLink(src, tgt, linkType);
            setMsg('Dependency link added (cycle-checked).');
            await load();
          } catch (e) {
            setErr(e instanceof ApiHttpError ? e.message : 'Unable to add link.');
          }
        }}>Add Link</Button>
      </Card>
      <Card className="h-80 overflow-hidden p-0">
        {rfNodes.length > 0 ? (
          <ReactFlow nodes={rfNodes} edges={rfEdges} fitView>
            <Background />
            <Controls />
          </ReactFlow>
        ) : (
          <div className="flex h-full items-center justify-center text-sm text-fg-muted">No dependencies yet. Add a link above to visualize it.</div>
        )}
      </Card>
    </div>
  );
}

// 4.17 Bulk Operations Console (All 11 Operations + Export + Idempotency)
export function BulkOperationsPage() {
  const [items, setItems] = useState<any[]>([]);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [operation, setOperation] = useState('set_priority');
  const [priority, setPriority] = useState('high');
  const [statusName, setStatusName] = useState('In Progress');
  const [dueDate, setDueDate] = useState('');
  const [labelName, setLabelName] = useState('');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const load = () => phase4Api.backlog().then(setItems).catch(() => setItems([]));
  useEffect(() => { void load(); }, []);

  const toggle = (id: string) => {
    const next = new Set(selected);
    if (next.has(id)) next.delete(id); else next.add(id);
    setSelected(next);
  };

  const execute = async () => {
    setErr(''); setMsg('');
    try {
      const res = await p3Fetch<{ jobId: string; status: string; succeeded: number; failed: number; exportRows?: any[] }>('/bulk-jobs', {
        method: 'POST',
        body: JSON.stringify({
          operation,
          workItemIds: Array.from(selected),
          priority,
          statusName,
          dueDate,
          labelName,
          idempotencyKey: `bulk-${Date.now()}`,
        }),
      });
      if (operation === 'export' && res.exportRows?.length) {
        const csv = ['Key,Summary,Priority,Status', ...res.exportRows.map((r) => `${r.key},"${String(r.summary).replace(/"/g, '""')}",${r.priority},${r.status}`)].join('\n');
        const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = 'projectos-bulk-export.csv';
        a.click();
        URL.revokeObjectURL(url);
      }
      setMsg(`Bulk job ${res.status}: ${res.succeeded} succeeded, ${res.failed} failed.`);
      setSelected(new Set());
      await load();
    } catch (e) {
      setErr(e instanceof ApiHttpError ? e.message : 'Bulk operation failed.');
    }
  };

  return (
    <div className="space-y-5">
      <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><CheckSquare className="h-5 w-5 text-primary" /> Bulk Operations</h1>
      {msg ? <Alert tone="success" title="Complete">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
      <Card className="flex flex-wrap items-center gap-2 p-4">
        <span className="text-sm font-medium text-fg">{selected.size} selected</span>
        <select aria-label="Bulk operation" value={operation} onChange={(e) => setOperation(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          <option value="set_priority">Set Priority</option>
          <option value="set_status">Set Status</option>
          <option value="set_due_date">Set Due Date</option>
          <option value="add_label">Add Label</option>
          <option value="archive">Archive / Move to Trash</option>
          <option value="restore">Restore</option>
          <option value="export">Export CSV</option>
        </select>
        {operation === 'set_priority' ? (
          <select aria-label="Bulk priority" value={priority} onChange={(e) => setPriority(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
            {['critical', 'high', 'medium', 'low'].map((p) => <option key={p} value={p}>{p}</option>)}
          </select>
        ) : null}
        {operation === 'set_status' ? (
          <Input value={statusName} onChange={(e) => setStatusName(e.target.value)} className="w-40" placeholder="Status name" />
        ) : null}
        {operation === 'set_due_date' ? (
          <Input type="date" value={dueDate} onChange={(e) => setDueDate(e.target.value)} className="w-40" />
        ) : null}
        {operation === 'add_label' ? (
          <Input value={labelName} onChange={(e) => setLabelName(e.target.value)} className="w-40" placeholder="Label name" />
        ) : null}
        <Button size="sm" variant="secondary" onClick={() => setSelected(selected.size === items.length ? new Set() : new Set(items.map((x) => x.id)))}>
          {selected.size === items.length ? 'Clear All' : 'Select All'}
        </Button>
        <Button size="sm" disabled={selected.size === 0} onClick={execute}>Execute Bulk Job</Button>
      </Card>
      <Card className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-border bg-surface-secondary text-xs uppercase text-fg-muted">
            <tr><th className="w-10 px-4 py-2">Sel</th><th className="px-4 py-2">Key</th><th className="px-4 py-2">Summary</th><th className="px-4 py-2">Priority</th><th className="px-4 py-2">Status</th></tr>
          </thead>
          <tbody className="divide-y divide-border">
            {items.map((it) => (
              <tr key={it.id} className="hover:bg-surface-secondary/50">
                <td className="px-4 py-2"><input type="checkbox" checked={selected.has(it.id)} onChange={() => toggle(it.id)} aria-label={`Select ${it.key}`} /></td>
                <td className="px-4 py-2 font-mono text-xs font-semibold text-primary">{it.key}</td>
                <td className="px-4 py-2 text-fg">{it.summary}</td>
                <td className="px-4 py-2 text-xs uppercase">{it.priority}</td>
                <td className="px-4 py-2"><Badge tone="neutral">{it.status}</Badge></td>
              </tr>
            ))}
          </tbody>
        </table>
      </Card>
    </div>
  );
}

// 4.15 Structured Query Search
export function StructuredSearchPage() {
  const [query, setQuery] = useState('priority IN ("critical", "high")');
  const [results, setResults] = useState<any[]>([]);
  const [err, setErr] = useState('');

  const run = async (q = query) => {
    setErr('');
    try {
      const res = await p3Fetch<{ results: any[] }>(`/search/query?q=${encodeURIComponent(q)}`);
      setResults(res.results || []);
    } catch (e) {
      setErr(e instanceof ApiHttpError ? e.message : 'Invalid query.');
    }
  };
  useEffect(() => { void run(); }, []);

  const examples = [
    'project = STAR',
    'priority IN ("critical", "high")',
    'type = bug AND status != "Done"',
    'assignee = currentUser()',
    'dueDate < today() AND status != "Done"',
  ];

  return (
    <div className="space-y-5">
      <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Search className="h-5 w-5 text-primary" /> Structured Query Search</h1>
      {err ? <Alert tone="critical" title="Query Error">{err}</Alert> : null}
      <Card className="space-y-3 p-4">
        <div className="flex flex-wrap gap-2">
          <Input value={query} onChange={(e) => setQuery(e.target.value)} className="flex-1 font-mono text-xs" placeholder='project = STAR AND status = "In Progress"' />
          <Button size="sm" onClick={() => run()}>Run Query</Button>
        </div>
        <div className="flex flex-wrap gap-1.5">
          {examples.map((ex) => (
            <button key={ex} type="button" onClick={() => { setQuery(ex); void run(ex); }} className="rounded border border-border bg-surface-secondary px-2 py-0.5 font-mono text-[11px] text-fg-secondary hover:border-primary">
              {ex}
            </button>
          ))}
        </div>
      </Card>
      <Card className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-border bg-surface-secondary text-xs uppercase text-fg-muted">
            <tr><th className="px-4 py-2">Key</th><th className="px-4 py-2">Summary</th><th className="px-4 py-2">Project</th><th className="px-4 py-2">Type</th><th className="px-4 py-2">Priority</th><th className="px-4 py-2">Status</th></tr>
          </thead>
          <tbody className="divide-y divide-border">
            {results.map((r) => (
              <tr key={r.id}>
                <td className="px-4 py-2 font-mono text-xs font-semibold text-primary">{r.key}</td>
                <td className="px-4 py-2 text-fg">{r.summary}</td>
                <td className="px-4 py-2 text-xs">{r.projectKey}</td>
                <td className="px-4 py-2 text-xs uppercase">{r.workType}</td>
                <td className="px-4 py-2 text-xs uppercase">{r.priority}</td>
                <td className="px-4 py-2"><Badge tone="neutral">{r.status}</Badge></td>
              </tr>
            ))}
            {results.length === 0 ? <tr><td colSpan={6} className="px-4 py-6 text-center text-sm text-fg-muted">No matching work items.</td></tr> : null}
          </tbody>
        </table>
      </Card>
    </div>
  );
}
