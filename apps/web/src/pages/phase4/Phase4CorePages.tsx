import { useEffect, useState } from 'react';
import {
  ArrowDown, ArrowUp, Bookmark, Clock, Flag, Layers, Play, Repeat,
  RotateCcw, SlidersHorizontal, Square, Trash2, Workflow,
} from 'lucide-react';
import { ReactFlow, Background, Controls, type Edge, type Node } from '@xyflow/react';
import '@xyflow/react/dist/style.css';
import { Alert, Badge, Button, Card, Input } from '@/components/ui';
import { apiClient } from '@/configuration/env';
import { ApiHttpError } from '@/services/phase3Api';
import { phase4Api } from '@/services/phase4Api';

// 4.02 Project Templates
export function ProjectTemplatesPage() {
  const [templates, setTemplates] = useState<any[]>([]);
  const [name, setName] = useState('');
  const [method, setMethod] = useState('kanban');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const load = () => phase4Api.templates().then(setTemplates).catch(() => setTemplates([]));
  useEffect(() => { void load(); }, []);

  const create = async () => {
    setErr(''); setMsg('');
    try {
      await phase4Api.createTemplate({ name, method, category: 'Custom' });
      setName('');
      setMsg('Custom template saved to PostgreSQL.');
      await load();
    } catch (e) {
      setErr(e instanceof ApiHttpError ? e.message : 'Unable to create template.');
    }
  };

  return (
    <div className="space-y-5">
      <div>
        <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Layers className="h-5 w-5 text-primary" /> Project Templates</h1>
        <p className="text-sm text-fg-secondary">12 ready-to-use system templates plus organization-scoped custom templates.</p>
      </div>
      {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
      <Card className="flex flex-wrap items-center gap-2 p-4">
        <Input placeholder="New custom template name…" value={name} onChange={(e) => setName(e.target.value)} className="max-w-xs" />
        <select value={method} onChange={(e) => setMethod(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          <option value="kanban">Kanban</option>
          <option value="scrum">Scrum</option>
          <option value="list">Simple Task List</option>
          <option value="custom">Custom Workflow</option>
        </select>
        <Button size="sm" disabled={!name.trim()} onClick={create}>Save Template</Button>
      </Card>
      <div className="grid grid-cols-1 gap-3 md:grid-cols-2 lg:grid-cols-3">
        {templates.map((t) => (
          <Card key={t.id} className="flex flex-col gap-2 p-4">
            <div className="flex items-center justify-between">
              <span className="font-semibold text-fg">{t.name}</span>
              <Badge tone={t.isSystem ? 'info' : 'neutral'}>{t.isSystem ? 'System' : 'Custom'}</Badge>
            </div>
            <p className="text-xs text-fg-secondary">{t.description || `${t.category} template`}</p>
            <div className="mt-auto flex items-center justify-between pt-2 text-xs text-fg-muted">
              <span className="uppercase">{t.method}</span>
              <span>v{t.version}</span>
            </div>
          </Card>
        ))}
      </div>
    </div>
  );
}

// 4.06 Sprints
export function SprintsPage() {
  const [projects, setProjects] = useState<any[]>([]);
  const [sprints, setSprints] = useState<any[]>([]);
  const [projectId, setProjectId] = useState('');
  const [name, setName] = useState('');
  const [goal, setGoal] = useState('');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const load = async () => {
    const [pRes, sRes] = await Promise.all([
      apiClient.listProjects().catch(() => ({ data: [] as any[] })),
      phase4Api.sprints().catch(() => [] as any[]),
    ]);
    setProjects(pRes.data);
    if (!projectId && pRes.data[0]?.id) setProjectId(pRes.data[0].id);
    setSprints(sRes);
  };
  useEffect(() => { void load(); }, []);

  const create = async () => {
    setErr(''); setMsg('');
    try {
      await phase4Api.createSprint({ projectId, name, goal });
      setName(''); setGoal('');
      setMsg('Sprint created.');
      await load();
    } catch (e) {
      setErr(e instanceof ApiHttpError ? e.message : 'Unable to create sprint.');
    }
  };

  return (
    <div className="space-y-5">
      <div>
        <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Repeat className="h-5 w-5 text-primary" /> Sprint Planning &amp; Management</h1>
        <p className="text-sm text-fg-secondary">Plan iterations, start active sprints, and complete sprints with real completed story points.</p>
      </div>
      {msg ? <Alert tone="success" title="Updated">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
      <Card className="flex flex-wrap items-center gap-2 p-4">
        <select value={projectId} onChange={(e) => setProjectId(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          {projects.map((p) => <option key={p.id} value={p.id}>{p.key} — {p.name}</option>)}
        </select>
        <Input placeholder="Sprint name (e.g. Sprint 15)" value={name} onChange={(e) => setName(e.target.value)} className="max-w-xs" />
        <Input placeholder="Sprint goal" value={goal} onChange={(e) => setGoal(e.target.value)} className="max-w-sm" />
        <Button size="sm" disabled={!projectId || !name.trim()} onClick={create}>Create Sprint</Button>
      </Card>
      <div className="space-y-2.5">
        {sprints.map((s) => (
          <Card key={s.id} className="flex flex-wrap items-center justify-between gap-3 p-4">
            <div>
              <div className="flex items-center gap-2">
                <span className="font-semibold text-fg">{s.name}</span>
                <Badge tone={s.status === 'active' ? 'success' : s.status === 'completed' ? 'info' : 'neutral'}>{s.status}</Badge>
                <span className="font-mono text-xs text-fg-muted">{s.projectKey}</span>
              </div>
              <p className="text-xs text-fg-secondary">{s.goal || 'No goal set'} · {s.itemCount} item(s) · {s.completedPoints}/{s.plannedPoints} pts</p>
            </div>
            <div className="flex gap-2">
              {s.status === 'planned' ? <Button size="sm" onClick={async () => { await phase4Api.startSprint(s.id); setMsg(`Started ${s.name}`); await load(); }}>Start Sprint</Button> : null}
              {s.status === 'active' ? <Button size="sm" variant="secondary" onClick={async () => { await phase4Api.completeSprint(s.id); setMsg(`Completed ${s.name}`); await load(); }}>Complete Sprint</Button> : null}
            </div>
          </Card>
        ))}
        {sprints.length === 0 ? <Card className="p-6 text-center text-sm text-fg-muted">No sprints yet. Create your first planned sprint above.</Card> : null}
      </div>
    </div>
  );
}

// 4.07 Product Backlog
export function BacklogPage() {
  const [items, setItems] = useState<any[]>([]);
  const [sprints, setSprints] = useState<any[]>([]);
  const [msg, setMsg] = useState('');

  const load = async () => {
    const [b, s] = await Promise.all([
      phase4Api.backlog().catch(() => []),
      phase4Api.sprints().catch(() => []),
    ]);
    setItems(b);
    setSprints(s.filter((x) => x.status !== 'completed'));
  };
  useEffect(() => { void load(); }, []);

  const nudge = async (it: any, delta: number) => {
    await phase4Api.updateBacklogRank(it.id, (it.backlogRank || 1000) + delta);
    setMsg(`Updated rank for ${it.key}`);
    await load();
  };

  return (
    <div className="space-y-5">
      <div>
        <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Layers className="h-5 w-5 text-primary" /> Product Backlog</h1>
        <p className="text-sm text-fg-secondary">Server-ranked backlog across projects with sprint assignment and story point totals.</p>
      </div>
      {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
      <Card className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-border bg-surface-secondary text-xs uppercase text-fg-muted">
            <tr>
              <th className="px-4 py-2">Key</th>
              <th className="px-4 py-2">Summary</th>
              <th className="px-4 py-2">Status</th>
              <th className="px-4 py-2">Priority</th>
              <th className="px-4 py-2">Pts</th>
              <th className="px-4 py-2">Assign Sprint</th>
              <th className="px-4 py-2">Rank</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {items.map((it) => (
              <tr key={it.id} className="hover:bg-surface-secondary/50">
                <td className="px-4 py-2 font-mono text-xs font-semibold text-primary">{it.key}</td>
                <td className="px-4 py-2 text-fg">{it.summary}</td>
                <td className="px-4 py-2"><Badge tone="neutral">{it.status}</Badge></td>
                <td className="px-4 py-2 text-xs uppercase text-fg-secondary">{it.priority}</td>
                <td className="px-4 py-2 text-xs">{it.storyPoints}</td>
                <td className="px-4 py-2">
                  <select
                    defaultValue={it.sprintId || ''}
                    onChange={async (e) => {
                      if (!e.target.value) return;
                      await phase4Api.addSprintItem(e.target.value, it.id);
                      setMsg(`Assigned ${it.key} to sprint.`);
                      await load();
                    }}
                    className="h-8 rounded border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg"
                  >
                    <option value="">Backlog</option>
                    {sprints.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
                  </select>
                </td>
                <td className="px-4 py-2">
                  <div className="flex gap-1">
                    <Button size="sm" variant="ghost" aria-label={`Move ${it.key} up`} onClick={() => nudge(it, -50)}><ArrowUp className="h-3.5 w-3.5" /></Button>
                    <Button size="sm" variant="ghost" aria-label={`Move ${it.key} down`} onClick={() => nudge(it, 50)}><ArrowDown className="h-3.5 w-3.5" /></Button>
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </Card>
    </div>
  );
}

// 4.11 Milestones
export function MilestonesPage() {
  const [projects, setProjects] = useState<any[]>([]);
  const [items, setItems] = useState<any[]>([]);
  const [projectId, setProjectId] = useState('');
  const [name, setName] = useState('');
  const [targetDate, setTargetDate] = useState('');
  const [msg, setMsg] = useState('');

  const load = async () => {
    const [p, m] = await Promise.all([
      apiClient.listProjects().catch(() => ({ data: [] as any[] })),
      phase4Api.milestones().catch(() => [] as any[]),
    ]);
    setProjects(p.data);
    if (!projectId && p.data[0]?.id) setProjectId(p.data[0].id);
    setItems(m);
  };
  useEffect(() => { void load(); }, []);

  return (
    <div className="space-y-5">
      <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Flag className="h-5 w-5 text-primary" /> Milestones</h1>
      {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
      <Card className="flex flex-wrap items-center gap-2 p-4">
        <select value={projectId} onChange={(e) => setProjectId(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          {projects.map((p) => <option key={p.id} value={p.id}>{p.key} — {p.name}</option>)}
        </select>
        <Input placeholder="Milestone name" value={name} onChange={(e) => setName(e.target.value)} className="max-w-xs" />
        <Input type="date" value={targetDate} onChange={(e) => setTargetDate(e.target.value)} className="max-w-[180px]" />
        <Button size="sm" disabled={!projectId || !name.trim()} onClick={async () => {
          await phase4Api.createMilestone({ projectId, name, targetDate });
          setName(''); setTargetDate('');
          setMsg('Milestone created.');
          await load();
        }}>Add Milestone</Button>
      </Card>
      <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
        {items.map((m) => (
          <Card key={m.id} className="flex items-center justify-between p-4">
            <div>
              <p className="font-semibold text-fg">{m.name}</p>
              <p className="text-xs text-fg-secondary">{m.projectKey} · Target: {m.targetDate ? String(m.targetDate).slice(0, 10) : 'TBD'}</p>
            </div>
            <select value={m.status} onChange={async (e) => { await phase4Api.updateMilestoneStatus(m.id, e.target.value); setMsg(`Updated ${m.name}`); await load(); }} className="h-8 rounded border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
              {['planned', 'in_progress', 'at_risk', 'achieved', 'missed', 'cancelled'].map((st) => <option key={st} value={st}>{st}</option>)}
            </select>
          </Card>
        ))}
        {items.length === 0 ? <Card className="p-6 text-center text-sm text-fg-muted md:col-span-2">No milestones yet.</Card> : null}
      </div>
    </div>
  );
}

// 4.04 Custom Fields
export function CustomFieldsPage() {
  const [fields, setFields] = useState<any[]>([]);
  const [name, setName] = useState('');
  const [fieldType, setFieldType] = useState('short_text');
  const [formulaExpr, setFormulaExpr] = useState('');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const load = () => phase4Api.customFields().then(setFields).catch(() => setFields([]));
  useEffect(() => { void load(); }, []);

  return (
    <div className="space-y-5">
      <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><SlidersHorizontal className="h-5 w-5 text-primary" /> Custom Field Engine</h1>
      {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
      <Card className="flex flex-wrap items-center gap-2 p-4">
        <Input placeholder="Field label" value={name} onChange={(e) => setName(e.target.value)} className="max-w-xs" />
        <select value={fieldType} onChange={(e) => setFieldType(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          {['short_text','long_text','number','decimal','currency','date','datetime','checkbox','dropdown','multi_select','radio','user','team','url','email','percentage','duration','formula'].map((t) => <option key={t} value={t}>{t}</option>)}
        </select>
        {fieldType === 'formula' ? <Input placeholder="e.g. (estimate - spent) * 2" value={formulaExpr} onChange={(e) => setFormulaExpr(e.target.value)} className="max-w-xs font-mono text-xs" /> : null}
        <Button size="sm" disabled={!name.trim()} onClick={async () => {
          setErr(''); setMsg('');
          try {
            await phase4Api.createCustomField({ name, fieldType, formulaExpr });
            setName(''); setFormulaExpr('');
            setMsg('Custom field saved.');
            await load();
          } catch (e) {
            setErr(e instanceof ApiHttpError ? e.message : 'Unable to save field.');
          }
        }}>Create Field</Button>
      </Card>
      <div className="grid grid-cols-1 gap-3 md:grid-cols-2 lg:grid-cols-3">
        {fields.map((f) => (
          <Card key={f.id} className="p-4">
            <div className="flex items-center justify-between">
              <span className="font-semibold text-fg">{f.name}</span>
              <Badge tone="neutral">{f.fieldType}</Badge>
            </div>
            <p className="mt-1 font-mono text-xs text-fg-muted">{f.fieldKey}</p>
            {f.formulaExpr ? <p className="mt-1 font-mono text-xs text-primary">{f.formulaExpr}</p> : null}
          </Card>
        ))}
        {fields.length === 0 ? <Card className="p-6 text-center text-sm text-fg-muted md:col-span-3">No custom fields defined yet.</Card> : null}
      </div>
    </div>
  );
}

// 4.08 Visual Workflow Builder (React Flow v12)
const DEFAULT_NODES: Node[] = [
  { id: 'todo', position: { x: 40, y: 80 }, data: { label: 'To Do (Start)' } },
  { id: 'prog', position: { x: 260, y: 80 }, data: { label: 'In Progress' } },
  { id: 'qa', position: { x: 480, y: 80 }, data: { label: 'QA Testing' } },
  { id: 'done', position: { x: 700, y: 80 }, data: { label: 'Done' } },
];
const DEFAULT_EDGES: Edge[] = [
  { id: 'e1', source: 'todo', target: 'prog', label: 'Start' },
  { id: 'e2', source: 'prog', target: 'qa', label: 'Review' },
  { id: 'e3', source: 'qa', target: 'done', label: 'Approve' },
  { id: 'e4', source: 'qa', target: 'prog', label: 'Reject' },
];

export function WorkflowBuilderPage() {
  const [drafts, setDrafts] = useState<any[]>([]);
  const [name, setName] = useState('Software Delivery Flow');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const load = () => phase4Api.workflowDrafts().then(setDrafts).catch(() => setDrafts([]));
  useEffect(() => { void load(); }, []);

  const save = async () => {
    setErr(''); setMsg('');
    try {
      await phase4Api.saveWorkflowDraft({
        name,
        nodes: [
          { id: 'todo', label: 'To Do', category: 'start' },
          { id: 'prog', label: 'In Progress', category: 'in_progress' },
          { id: 'qa', label: 'QA Testing', category: 'in_progress' },
          { id: 'done', label: 'Done', category: 'done' },
        ],
        edges: [
          { id: 'e1', source: 'todo', target: 'prog', label: 'Start' },
          { id: 'e2', source: 'prog', target: 'qa', label: 'Review' },
          { id: 'e3', source: 'qa', target: 'done', label: 'Approve' },
          { id: 'e4', source: 'qa', target: 'prog', label: 'Reject' },
        ],
      });
      setMsg('Workflow draft validated and saved.');
      await load();
    } catch (e) {
      setErr(e instanceof ApiHttpError ? e.message : 'Unable to save draft.');
    }
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Workflow className="h-5 w-5 text-primary" /> Visual Workflow Builder</h1>
          <p className="text-sm text-fg-secondary">Interactive workflow designer with server-side reachability and start/completion validation.</p>
        </div>
        <div className="flex gap-2">
          <Input value={name} onChange={(e) => setName(e.target.value)} className="w-56" />
          <Button size="sm" onClick={save}>Save Draft</Button>
        </div>
      </div>
      {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
      <Card className="h-72 overflow-hidden p-0">
        <ReactFlow nodes={DEFAULT_NODES} edges={DEFAULT_EDGES} fitView>
          <Background />
          <Controls />
        </ReactFlow>
      </Card>
      <div className="space-y-2">
        {drafts.map((d) => (
          <Card key={d.id} className="flex items-center justify-between p-4">
            <div>
              <span className="font-semibold text-fg">{d.name}</span>{' '}
              <Badge tone={d.status === 'published' ? 'success' : 'neutral'}>{d.status} v{d.version}</Badge>
            </div>
            {d.status !== 'published' ? (
              <Button size="sm" variant="secondary" onClick={async () => { await phase4Api.publishWorkflowDraft(d.id); setMsg(`Published ${d.name}`); await load(); }}>Publish</Button>
            ) : null}
          </Card>
        ))}
      </div>
    </div>
  );
}

// 4.18 Time Tracking & Live Timer
export function TimeTrackingPage() {
  const [items, setItems] = useState<any[]>([]);
  const [logs, setLogs] = useState<any[]>([]);
  const [timer, setTimer] = useState<any | null>(null);
  const [workItemId, setWorkItemId] = useState('');
  const [mins, setMins] = useState('30');
  const [desc, setDesc] = useState('');
  const [msg, setMsg] = useState('');

  const load = async () => {
    const [b, l, t] = await Promise.all([
      phase4Api.backlog().catch(() => []),
      phase4Api.workLogs().catch(() => []),
      phase4Api.activeTimer().catch(() => null),
    ]);
    setItems(b);
    if (!workItemId && b[0]?.id) setWorkItemId(b[0].id);
    setLogs(l);
    setTimer(t);
  };
  useEffect(() => { void load(); }, []);

  return (
    <div className="space-y-5">
      <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Clock className="h-5 w-5 text-primary" /> Time Tracking &amp; Work Logs</h1>
      {msg ? <Alert tone="success" title="Logged">{msg}</Alert> : null}
      <Card className="flex flex-wrap items-center justify-between gap-3 p-4">
        <div>
          <p className="text-sm font-semibold text-fg">{timer ? `Running timer on ${timer.itemKey}: ${Math.floor(timer.elapsedSeconds / 60)}m ${timer.elapsedSeconds % 60}s` : 'No active timer running'}</p>
          <p className="text-xs text-fg-secondary">Server-authoritative timestamps recover automatically across browser refreshes.</p>
        </div>
        {timer ? (
          <Button size="sm" variant="danger" onClick={async () => { const r = await phase4Api.stopTimer(); setMsg(`Stopped timer and logged ${r.durationMinutes} min.`); await load(); }}><Square className="mr-1 h-3.5 w-3.5" /> Stop &amp; Log</Button>
        ) : (
          <Button size="sm" disabled={!workItemId} onClick={async () => { await phase4Api.startTimer(workItemId, desc); setMsg('Timer started.'); await load(); }}><Play className="mr-1 h-3.5 w-3.5" /> Start Timer</Button>
        )}
      </Card>
      <Card className="flex flex-wrap items-center gap-2 p-4">
        <select value={workItemId} onChange={(e) => setWorkItemId(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          {items.map((it) => <option key={it.id} value={it.id}>{it.key} — {it.summary}</option>)}
        </select>
        <Input type="number" min={1} max={1440} value={mins} onChange={(e) => setMins(e.target.value)} className="w-24" placeholder="Mins" />
        <Input placeholder="Work log description" value={desc} onChange={(e) => setDesc(e.target.value)} className="max-w-sm" />
        <Button size="sm" disabled={!workItemId} onClick={async () => {
          await phase4Api.createWorkLog({ workItemId, durationMinutes: Number(mins) || 30, description: desc });
          setDesc('');
          setMsg(`Logged ${mins} minutes.`);
          await load();
        }}>Log Time</Button>
      </Card>
      <Card className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-border bg-surface-secondary text-xs uppercase text-fg-muted">
            <tr><th className="px-4 py-2">Date</th><th className="px-4 py-2">Item</th><th className="px-4 py-2">User</th><th className="px-4 py-2">Minutes</th><th className="px-4 py-2">Notes</th></tr>
          </thead>
          <tbody className="divide-y divide-border">
            {logs.map((l) => (
              <tr key={l.id}>
                <td className="px-4 py-2 text-xs">{String(l.workDate).slice(0, 10)}</td>
                <td className="px-4 py-2 font-mono text-xs text-primary">{l.itemKey}</td>
                <td className="px-4 py-2 text-xs">{l.userName}</td>
                <td className="px-4 py-2 text-xs font-semibold">{l.durationMinutes}m</td>
                <td className="px-4 py-2 text-xs text-fg-secondary">{l.description}</td>
              </tr>
            ))}
            {logs.length === 0 ? <tr><td colSpan={5} className="px-4 py-6 text-center text-sm text-fg-muted">No work logs recorded yet.</td></tr> : null}
          </tbody>
        </table>
      </Card>
    </div>
  );
}

// 4.16 Saved Views
export function SavedViewsPage() {
  const [views, setViews] = useState<any[]>([]);
  const [name, setName] = useState('');
  const [viewType, setViewType] = useState('table');
  const [visibility, setVisibility] = useState('personal');
  const [msg, setMsg] = useState('');

  const load = () => phase4Api.savedViews().then(setViews).catch(() => setViews([]));
  useEffect(() => { void load(); }, []);

  return (
    <div className="space-y-5">
      <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Bookmark className="h-5 w-5 text-primary" /> Saved Views</h1>
      {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
      <Card className="flex flex-wrap items-center gap-2 p-4">
        <Input placeholder="View name" value={name} onChange={(e) => setName(e.target.value)} className="max-w-xs" />
        <select value={viewType} onChange={(e) => setViewType(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          {['table', 'board', 'calendar', 'timeline', 'backlog'].map((t) => <option key={t} value={t}>{t}</option>)}
        </select>
        <select value={visibility} onChange={(e) => setVisibility(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          {['personal', 'project', 'organization'].map((v) => <option key={v} value={v}>{v}</option>)}
        </select>
        <Button size="sm" disabled={!name.trim()} onClick={async () => { await phase4Api.createSavedView({ name, viewType, visibility }); setName(''); setMsg('Saved view created.'); await load(); }}>Save View</Button>
      </Card>
      <div className="grid grid-cols-1 gap-3 md:grid-cols-3">
        {views.map((v) => (
          <Card key={v.id} className="flex items-center justify-between p-4">
            <div>
              <p className="font-semibold text-fg">{v.name}</p>
              <p className="text-xs uppercase text-fg-muted">{v.viewType} · {v.visibility}</p>
            </div>
            <Button size="sm" variant="ghost" aria-label={`Delete ${v.name}`} onClick={async () => { await phase4Api.deleteSavedView(v.id); await load(); }}><Trash2 className="h-4 w-4" /></Button>
          </Card>
        ))}
        {views.length === 0 ? <Card className="p-6 text-center text-sm text-fg-muted md:col-span-3">No saved views yet.</Card> : null}
      </div>
    </div>
  );
}

// 4.21 Trash & Recovery
export function TrashRecoveryPage() {
  const [entries, setEntries] = useState<any[]>([]);
  const [msg, setMsg] = useState('');

  const load = () => phase4Api.trash().then(setEntries).catch(() => setEntries([]));
  useEffect(() => { void load(); }, []);

  return (
    <div className="space-y-5">
      <div>
        <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Trash2 className="h-5 w-5 text-primary" /> Recycle Bin &amp; Recovery</h1>
        <p className="text-sm text-fg-secondary">Soft-deleted items remain recoverable for 30 days. Restoration validates tenant and entity availability.</p>
      </div>
      {msg ? <Alert tone="success" title="Restored">{msg}</Alert> : null}
      <Card className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-border bg-surface-secondary text-xs uppercase text-fg-muted">
            <tr><th className="px-4 py-2">Type</th><th className="px-4 py-2">Key</th><th className="px-4 py-2">Title</th><th className="px-4 py-2">Retention Until</th><th className="px-4 py-2">Action</th></tr>
          </thead>
          <tbody className="divide-y divide-border">
            {entries.map((e) => (
              <tr key={e.id}>
                <td className="px-4 py-2 text-xs uppercase text-fg-muted">{e.entityType}</td>
                <td className="px-4 py-2 font-mono text-xs text-primary">{e.entityKey}</td>
                <td className="px-4 py-2 text-fg">{e.title}</td>
                <td className="px-4 py-2 text-xs text-fg-secondary">{String(e.retentionUntil).slice(0, 10)}</td>
                <td className="px-4 py-2">
                  <Button size="sm" variant="secondary" onClick={async () => { await phase4Api.restoreTrash(e.id); setMsg(`Restored ${e.entityKey || e.title}`); await load(); }}><RotateCcw className="mr-1 h-3.5 w-3.5" /> Restore</Button>
                </td>
              </tr>
            ))}
            {entries.length === 0 ? <tr><td colSpan={5} className="px-4 py-6 text-center text-sm text-fg-muted">Recycle bin is empty.</td></tr> : null}
          </tbody>
        </table>
      </Card>
    </div>
  );
}
