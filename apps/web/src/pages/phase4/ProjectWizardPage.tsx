import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { ArrowLeft, ArrowRight, Check, FolderPlus } from 'lucide-react';
import { Alert, Badge, Button, Card, Input, Label } from '@/components/ui';
import { apiClient } from '@/configuration/env';
import { ApiHttpError, p3Fetch } from '@/services/phase3Api';
import { phase4Api } from '@/services/phase4Api';

const DRAFT_KEY = 'projectos-project-wizard-draft';

const STEPS = [
  'Template',
  'Details',
  'Method',
  'Members',
  'Workflow & Progress',
  'Review & Create',
];

export function ProjectWizardPage() {
  const nav = useNavigate();
  const [step, setStep] = useState(0);
  const [templates, setTemplates] = useState<any[]>([]);
  const [employees, setEmployees] = useState<any[]>([]);
  const [saving, setSaving] = useState(false);
  const [err, setErr] = useState('');

  const [form, setForm] = useState(() => {
    try {
      const raw = localStorage.getItem(DRAFT_KEY);
      if (raw) return JSON.parse(raw);
    } catch {
      // ignore invalid draft
    }
    return {
      template: 'software_development',
      name: '',
      key: '',
      description: '',
      category: 'Software Engineering',
      priority: 'medium',
      visibility: 'internal',
      startDate: '',
      targetDate: '',
      timezone: 'Asia/Kolkata',
      method: 'kanban',
      memberIds: [] as string[],
      progressMethod: 'stage_weight',
      blockedPolicy: 'preserve_previous',
    };
  });

  useEffect(() => {
    void phase4Api.templates().then(setTemplates).catch(() => setTemplates([]));
    void p3Fetch<any[]>('/employees').then(setEmployees).catch(() => setEmployees([]));
  }, []);

  useEffect(() => {
    try {
      localStorage.setItem(DRAFT_KEY, JSON.stringify(form));
    } catch {
      // ignore quota error
    }
  }, [form]);

  const set = (k: string, v: any) => setForm((prev: any) => ({ ...prev, [k]: v }));
  const toggleMember = (uid: string) => {
    const cur: string[] = form.memberIds || [];
    set('memberIds', cur.includes(uid) ? cur.filter((x) => x !== uid) : [...cur, uid]);
  };

  const canAdvance = () => {
    if (step === 1) {
      return form.name.trim().length >= 2 && /^[A-Z][A-Z0-9]{1,9}$/.test(form.key.trim().toUpperCase());
    }
    return true;
  };

  const submit = async () => {
    setErr('');
    setSaving(true);
    try {
      const key = form.key.trim().toUpperCase();
      const created = await apiClient.createProject({
        name: form.name.trim(),
        key,
        description: form.description,
        category: form.category,
        template: ['software_development', 'kanban', 'scrum', 'bug_tracking', 'customer_support', 'business_operations', 'blank'].includes(form.template)
          ? form.template
          : 'kanban',
        priority: form.priority as any,
        visibility: form.visibility as any,
        startDate: form.startDate || undefined,
        targetDate: form.targetDate || undefined,
      } as any);
      const pid = (created as any)?.data?.id || (created as any)?.id;
      if (pid) {
        await phase4Api.updateProjectSettings(pid, {
          progressMethod: form.progressMethod,
          blockedPolicy: form.blockedPolicy,
          timezone: form.timezone,
          methodTag: form.method,
        }).catch(() => {});
      }
      localStorage.removeItem(DRAFT_KEY);
      nav(pid ? `/projects/${pid}` : '/projects');
    } catch (e) {
      setErr(e instanceof ApiHttpError ? e.message : (e instanceof Error ? e.message : 'Unable to create project.'));
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="mx-auto max-w-4xl space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><FolderPlus className="h-5 w-5 text-primary" /> Create Project Wizard</h1>
          <p className="text-sm text-fg-secondary">Step {step + 1} of {STEPS.length}: {STEPS[step]}. Draft saves automatically.</p>
        </div>
        <Button size="sm" variant="secondary" onClick={() => { localStorage.removeItem(DRAFT_KEY); nav('/projects'); }}>Cancel</Button>
      </div>

      {/* Stepper */}
      <div className="grid grid-cols-3 gap-1.5 sm:grid-cols-6">
        {STEPS.map((lbl, idx) => (
          <button
            key={lbl}
            type="button"
            onClick={() => idx <= step && setStep(idx)}
            className={`rounded-md border px-2 py-1.5 text-left text-xs font-medium ${idx === step ? 'border-primary bg-primary-soft text-primary' : idx < step ? 'border-success/40 bg-surface text-fg' : 'border-border bg-surface-secondary text-fg-muted'}`}
          >
            <span className="mr-1 font-mono">{idx + 1}.</span>{lbl}
          </button>
        ))}
      </div>

      {err ? <Alert tone="critical" title="Validation / API Error">{err}</Alert> : null}

      <Card className="space-y-4 p-6">
        {step === 0 ? (
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {templates.map((t) => (
              <button
                key={t.id}
                type="button"
                onClick={() => { set('template', t.key); set('method', t.method || 'kanban'); }}
                className={`rounded-lg border p-3 text-left transition ${form.template === t.key ? 'border-primary bg-primary-soft/50' : 'border-border bg-surface hover:border-primary/60'}`}
              >
                <div className="flex items-center justify-between">
                  <span className="text-sm font-semibold text-fg">{t.name}</span>
                  {form.template === t.key ? <Check className="h-4 w-4 text-primary" /> : null}
                </div>
                <p className="mt-1 text-xs text-fg-secondary">{t.description || t.category}</p>
                <Badge tone="neutral" className="mt-2">{t.method}</Badge>
              </button>
            ))}
          </div>
        ) : null}

        {step === 1 ? (
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <Label htmlFor="wiz-name">Project Name *</Label>
              <Input id="wiz-name" value={form.name} onChange={(e) => set('name', e.target.value)} placeholder="e.g. Star Investigator OCR" />
            </div>
            <div>
              <Label htmlFor="wiz-key">Project Key * (A-Z, 2–10 chars)</Label>
              <Input id="wiz-key" value={form.key} onChange={(e) => set('key', e.target.value.toUpperCase())} placeholder="e.g. STAR2" className="font-mono uppercase" />
            </div>
            <div className="sm:col-span-2">
              <Label htmlFor="wiz-desc">Description</Label>
              <Input id="wiz-desc" value={form.description} onChange={(e) => set('description', e.target.value)} placeholder="Short project scope and goals" />
            </div>
            <div>
              <Label htmlFor="wiz-pri">Priority</Label>
              <select id="wiz-pri" value={form.priority} onChange={(e) => set('priority', e.target.value)} className="h-10 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
                {['low', 'medium', 'high', 'critical'].map((p) => <option key={p} value={p}>{p}</option>)}
              </select>
            </div>
            <div>
              <Label htmlFor="wiz-vis">Visibility</Label>
              <select id="wiz-vis" value={form.visibility} onChange={(e) => set('visibility', e.target.value)} className="h-10 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
                <option value="internal">Internal</option>
                <option value="private">Private</option>
                <option value="client_visible">Client Visible</option>
              </select>
            </div>
            <div>
              <Label htmlFor="wiz-start">Start Date</Label>
              <Input id="wiz-start" type="date" value={form.startDate} onChange={(e) => set('startDate', e.target.value)} />
            </div>
            <div>
              <Label htmlFor="wiz-target">Target Date</Label>
              <Input id="wiz-target" type="date" value={form.targetDate} onChange={(e) => set('targetDate', e.target.value)} />
            </div>
          </div>
        ) : null}

        {step === 2 ? (
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            {[
              { id: 'kanban', title: 'Kanban Board', desc: 'Continuous flow with WIP limits and column mapping.' },
              { id: 'scrum', title: 'Scrum Sprints', desc: 'Sprint planning, backlog ranking, burndown, and velocity.' },
              { id: 'list', title: 'Simple Task List', desc: 'Lightweight structured table for ops and personal work.' },
              { id: 'custom', title: 'Custom Workflow', desc: 'Visual React Flow workflow with custom status rules.' },
            ].map((m) => (
              <button
                key={m.id}
                type="button"
                onClick={() => set('method', m.id)}
                className={`rounded-lg border p-4 text-left ${form.method === m.id ? 'border-primary bg-primary-soft/50' : 'border-border bg-surface'}`}
              >
                <p className="font-semibold text-fg">{m.title}</p>
                <p className="mt-1 text-xs text-fg-secondary">{m.desc}</p>
              </button>
            ))}
          </div>
        ) : null}

        {step === 3 ? (
          <div className="space-y-2">
            <p className="text-sm text-fg-secondary">Select initial project team members ({form.memberIds.length} selected):</p>
            <div className="max-h-60 space-y-1.5 overflow-y-auto">
              {employees.map((emp) => {
                const uid = emp.userId || emp.id;
                const checked = form.memberIds.includes(uid);
                return (
                  <label key={uid} className="flex cursor-pointer items-center justify-between rounded border border-border px-3 py-2 text-sm hover:bg-surface-secondary">
                    <span className="flex items-center gap-2">
                      <input type="checkbox" checked={checked} onChange={() => toggleMember(uid)} />
                      <span className="font-medium text-fg">{emp.displayName || emp.fullName}</span>
                      <span className="text-xs text-fg-muted">{emp.email}</span>
                    </span>
                    <Badge tone="neutral">{emp.roleName || emp.roleKey}</Badge>
                  </label>
                );
              })}
            </div>
          </div>
        ) : null}

        {step === 4 ? (
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <Label htmlFor="wiz-pmethod">Automatic Progress Method</Label>
              <select id="wiz-pmethod" value={form.progressMethod} onChange={(e) => set('progressMethod', e.target.value)} className="h-10 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
                <option value="stage_weight">Workflow Stage Weight (default)</option>
                <option value="weighted_estimate">Weighted Estimate Hours</option>
                <option value="count">Completion Count</option>
              </select>
            </div>
            <div>
              <Label htmlFor="wiz-blocked">Blocked Task Policy</Label>
              <select id="wiz-blocked" value={form.blockedPolicy} onChange={(e) => set('blockedPolicy', e.target.value)} className="h-10 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
                <option value="preserve_previous">Preserve Previous Stage Value</option>
                <option value="half">Count 50% of Stage Value</option>
                <option value="zero">Count 0% While Blocked</option>
              </select>
            </div>
            <div>
              <Label htmlFor="wiz-tz">Project Timezone</Label>
              <Input id="wiz-tz" value={form.timezone} onChange={(e) => set('timezone', e.target.value)} />
            </div>
          </div>
        ) : null}

        {step === 5 ? (
          <div className="space-y-3 text-sm">
            <h2 className="font-semibold text-fg">Review Project Configuration</h2>
            <dl className="grid grid-cols-2 gap-2 rounded-lg border border-border bg-surface-secondary p-4">
              <dt className="text-fg-muted">Template</dt><dd className="font-medium text-fg">{form.template}</dd>
              <dt className="text-fg-muted">Name / Key</dt><dd className="font-medium text-fg">{form.name} (<span className="font-mono">{form.key.toUpperCase()}</span>)</dd>
              <dt className="text-fg-muted">Method</dt><dd className="font-medium uppercase text-fg">{form.method}</dd>
              <dt className="text-fg-muted">Priority / Visibility</dt><dd className="font-medium text-fg">{form.priority} / {form.visibility}</dd>
              <dt className="text-fg-muted">Members Selected</dt><dd className="font-medium text-fg">{form.memberIds.length}</dd>
              <dt className="text-fg-muted">Progress Engine</dt><dd className="font-medium text-fg">{form.progressMethod} ({form.blockedPolicy})</dd>
            </dl>
          </div>
        ) : null}
      </Card>

      <div className="flex justify-between">
        <Button size="sm" variant="secondary" disabled={step === 0 || saving} onClick={() => setStep((s) => Math.max(0, s - 1))}>
          <ArrowLeft className="mr-1 h-4 w-4" /> Previous
        </Button>
        {step < STEPS.length - 1 ? (
          <Button size="sm" disabled={!canAdvance()} onClick={() => setStep((s) => s + 1)}>
            Next <ArrowRight className="ml-1 h-4 w-4" />
          </Button>
        ) : (
          <Button size="sm" disabled={saving || !form.name || !form.key} onClick={submit}>
            {saving ? 'Creating…' : 'Create Project'}
          </Button>
        )}
      </div>
    </div>
  );
}
