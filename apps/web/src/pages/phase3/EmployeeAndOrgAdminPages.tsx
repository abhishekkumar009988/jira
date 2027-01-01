import { useEffect, useMemo, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { ArrowLeft, Building2, CheckCircle2, RefreshCcw, Shield, Trash2, UserMinus, Users } from 'lucide-react';
import { Alert, Badge, Button, Card, Input, Label } from '@/components/ui';
import { ApiHttpError, phase3Api } from '@/services/phase3Api';

const initials = (name: string) =>
  (name || '?')
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase() || '')
    .join('');

// Section 1 & Section 2: Complete Employee Details + Task Reassignment
export function EmployeeDetailsPage() {
  const { id = '' } = useParams();
  const nav = useNavigate();
  const [tab, setTab] = useState<'profile' | 'roles' | 'projects' | 'assignments' | 'activity'>('profile');
  const [data, setData] = useState<any>(null);
  const [depts, setDepts] = useState<any[]>([]);
  const [teams, setTeams] = useState<any[]>([]);
  const [roles, setRoles] = useState<any[]>([]);
  const [members, setMembers] = useState<any[]>([]);
  const [assignments, setAssignments] = useState<any>(null);
  const [form, setForm] = useState<Record<string, string>>({});
  const [dirty, setDirty] = useState(false);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const [confirmAction, setConfirmAction] = useState<null | 'suspend' | 'reactivate' | 'offboard' | 'remove'>(null);
  const [actionReason, setActionReason] = useState('');
  const [secRoleKey, setSecRoleKey] = useState('');
  const [addTeamId, setAddTeamId] = useState('');

  // Task reassignment state
  const [projFilter, setProjFilter] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [selectedItems, setSelectedItems] = useState<Record<string, boolean>>({});
  const [rowTargets, setRowTargets] = useState<Record<string, string>>({});
  const [bulkTarget, setBulkTarget] = useState('');
  const [leadTransfers, setLeadTransfers] = useState<Record<string, string>>({});
  const [previewOpen, setPreviewOpen] = useState(false);

  const loadAll = async () => {
    setLoading(true);
    setErr('');
    try {
      const [det, dList, tList, rList, mList, asn] = await Promise.all([
        phase3Api.employeeDetails(id),
        phase3Api.departments(false).catch(() => []),
        phase3Api.teams({ includeArchived: false }).catch(() => []),
        phase3Api.roles().catch(() => []),
        phase3Api.employees('', '').catch(() => []),
        phase3Api.employeeAssignments(id).catch(() => null),
      ]);
      setData(det);
      setDepts(dList);
      setTeams(tList);
      setRoles(rList);
      setMembers(mList);
      setAssignments(asn);
      const p = det.profile || {};
      setForm({
        jobTitle: p.jobTitle ?? '',
        employeeCode: p.employeeCode ?? '',
        phone: p.phone ?? '',
        location: p.location ?? '',
        timezone: p.timezone ?? 'UTC',
        departmentId: p.departmentId ?? '',
        managerUserId: p.managerUserId ?? '',
        employmentType: p.employmentType ?? 'full_time',
        joinedOn: p.joinedOn ? String(p.joinedOn).slice(0, 10) : '',
      });
      setDirty(false);
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Unable to load employee details.');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (id) void loadAll();
  }, [id]);

  useEffect(() => {
    const onBeforeUnload = (e: BeforeUnloadEvent) => {
      if (dirty) {
        e.preventDefault();
        e.returnValue = '';
      }
    };
    window.addEventListener('beforeunload', onBeforeUnload);
    return () => window.removeEventListener('beforeunload', onBeforeUnload);
  }, [dirty]);

  const fieldAccess: Record<string, string> = data?.fieldAccess || {};
  const isHidden = (f: string) => fieldAccess[f] === 'hidden';
  const isReadOnly = (f: string) => fieldAccess[f] === 'read_only' || fieldAccess[f] === 'hidden';

  const setField = (k: string, v: string) => {
    setForm((prev) => ({ ...prev, [k]: v }));
    setDirty(true);
  };

  const saveProfile = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setErr('');
    setMsg('');
    try {
      const payload: Record<string, any> = {
        departmentId: form.departmentId,
        managerUserId: form.managerUserId,
        employmentType: form.employmentType,
        joinedOn: form.joinedOn,
      };
      if (!isReadOnly('job_title')) payload.jobTitle = form.jobTitle;
      if (!isReadOnly('employee_code')) payload.employeeCode = form.employeeCode;
      if (!isReadOnly('phone')) payload.phone = form.phone;
      if (!isReadOnly('location')) payload.location = form.location;
      if (!isReadOnly('timezone')) payload.timezone = form.timezone;
      await phase3Api.updateEmployee(id, payload);
      setMsg('Employee profile saved to PostgreSQL.');
      setDirty(false);
      await loadAll();
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Failed to save employee profile.');
    } finally {
      setSaving(false);
    }
  };

  const runLifecycle = async () => {
    if (!confirmAction) return;
    setSaving(true);
    setErr('');
    setMsg('');
    try {
      if (confirmAction === 'remove') {
        await phase3Api.removeEmployee(id, actionReason || 'Removed by administrator');
        setConfirmAction(null);
        nav('/employees');
        return;
      }
      await phase3Api.memberLifecycle(id, confirmAction, actionReason || `${confirmAction} by admin`);
      setMsg(`Employee ${confirmAction} completed.`);
      setConfirmAction(null);
      setActionReason('');
      await loadAll();
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Lifecycle action blocked.');
      setConfirmAction(null);
    } finally {
      setSaving(false);
    }
  };

  const workItems: any[] = assignments?.workItems || [];
  const filteredItems = useMemo(() => {
    return workItems.filter((w) => {
      if (projFilter && w.projectId !== projFilter) return false;
      if (statusFilter && w.statusCategory !== statusFilter) return false;
      return true;
    });
  }, [workItems, projFilter, statusFilter]);

  const projectOptions = useMemo(() => {
    const map = new Map<string, string>();
    for (const w of workItems) map.set(w.projectId, `${w.projectKey} — ${w.projectName}`);
    return Array.from(map.entries());
  }, [workItems]);

  const selectedList = filteredItems.filter((w) => selectedItems[w.id]);
  const proposedTransfers = Object.entries(leadTransfers).filter(([, v]) => v !== '');

  const confirmReassign = async () => {
    setSaving(true);
    setErr('');
    setMsg('');
    try {
      const itemsPayload = selectedList.map((w) => {
        const chosen = rowTargets[w.id] ?? bulkTarget;
        return {
          workItemId: w.id,
          toUserId: chosen === '' || chosen === '__UNASSIGN__' ? null : chosen,
          expectedUpdatedAt: w.updatedAt,
        };
      });
      const leadPayload = proposedTransfers.map(([projectId, toUserId]) => ({
        projectId,
        toUserId: toUserId === '__UNASSIGN__' ? null : toUserId,
      }));
      const res = await phase3Api.batchReassignTasks(id, { items: itemsPayload, projectLeadTransfers: leadPayload });
      setMsg(`Reassigned ${res.reassignedCount} item(s), unassigned ${res.unassignedCount}, transferred ${res.projectsTransferred} project lead(s). Historical authorship preserved.`);
      setPreviewOpen(false);
      setSelectedItems({});
      setLeadTransfers({});
      await loadAll();
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Reassignment failed.');
    } finally {
      setSaving(false);
    }
  };

  if (loading) {
    return <Card className="p-6 text-sm text-fg-muted">Loading employee details…</Card>;
  }
  if (!data?.profile) {
    return (
      <div className="space-y-4">
        <Link to="/employees" className="inline-flex items-center gap-1.5 text-sm text-primary hover:underline"><ArrowLeft className="h-4 w-4" /> Back to Employees</Link>
        <Alert tone="critical" title="Employee unavailable">{err || 'Employee not found in this organization.'}</Alert>
      </div>
    );
  }

  const p = data.profile;
  const repl: any[] = assignments?.eligibleReplacements || [];
  const sum = assignments?.summary || { total: 0, open: 0, inProgress: 0, bugs: 0, overdue: 0, blocked: 0, projectOwnershipCount: 0 };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-3">
          <Link to="/employees" aria-label="Back to employee directory" className="rounded-md border border-border p-2 hover:bg-surface-secondary">
            <ArrowLeft className="h-4 w-4 text-fg" />
          </Link>
          <div className="flex h-12 w-12 items-center justify-center rounded-full bg-primary-soft text-base font-semibold text-primary-soft-fg">
            {initials(p.fullName)}
          </div>
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <h1 className="text-xl font-semibold text-fg">{p.fullName}</h1>
              <Badge tone={p.status === 'active' ? 'success' : p.status === 'suspended' ? 'warning' : 'critical'}>{p.status}</Badge>
              <Badge tone="neutral">{p.roleName}</Badge>
              {p.invitationStatus ? <Badge tone="info">Invite: {p.invitationStatus}</Badge> : null}
            </div>
            <p className="text-xs text-fg-muted">
              {isHidden('email') ? 'Email hidden by role policy' : p.email} · Joined {new Date(p.joinedAt).toLocaleDateString()}
              {p.mfaEnabled !== undefined ? ` · MFA ${p.mfaEnabled ? 'Enabled' : 'Disabled'}` : ''}
            </p>
          </div>
        </div>
        <div className="flex flex-wrap gap-2">
          {p.roleKey !== 'owner' && p.status === 'active' ? (
            <>
              <Button size="sm" variant="secondary" onClick={() => setConfirmAction('suspend')}>Suspend</Button>
              <Button size="sm" variant="secondary" onClick={() => setConfirmAction('offboard')}>Offboard</Button>
              <Button size="sm" variant="ghost" onClick={() => setConfirmAction('remove')}><UserMinus className="h-4 w-4" /> Remove</Button>
            </>
          ) : p.status === 'suspended' ? (
            <Button size="sm" variant="secondary" onClick={() => setConfirmAction('reactivate')}>Reactivate</Button>
          ) : null}
        </div>
      </div>

      {dirty ? <Alert tone="warning" title="Unsaved changes">You have unsaved profile edits. Save changes before leaving this page.</Alert> : null}
      {msg ? <Alert tone="success" title="Success">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Action blocked">{err}</Alert> : null}

      {confirmAction ? (
        <Card className="border-critical/40 bg-critical-soft p-4 space-y-3" role="alertdialog" aria-label={`Confirm ${confirmAction}`}>
          <p className="text-sm font-semibold text-critical-fg">Confirm {confirmAction} for {p.fullName}?</p>
          <p className="text-xs text-fg-secondary">
            {confirmAction === 'remove'
              ? 'Soft-deletes organization membership only. Historical work item authorship, audit logs, and memberships in other organizations remain preserved.'
              : confirmAction === 'offboard'
                ? 'Marks member offboarded, revokes active sessions and WebSockets, and unassigns open tasks.'
                : confirmAction === 'suspend'
                  ? 'Revokes active sessions and WebSocket connections immediately.'
                  : 'Restores active membership access.'}
          </p>
          <Input placeholder="Optional reason (recorded in audit log)" value={actionReason} onChange={(e) => setActionReason(e.target.value)} />
          <div className="flex gap-2">
            <Button size="sm" disabled={saving} onClick={runLifecycle}>Yes, Confirm {confirmAction}</Button>
            <Button size="sm" variant="secondary" onClick={() => setConfirmAction(null)}>Cancel</Button>
          </div>
        </Card>
      ) : null}

      <div className="flex flex-wrap gap-1 border-b border-border" role="tablist" aria-label="Employee detail sections">
        {[
          { k: 'profile', label: 'Profile & Edit' },
          { k: 'roles', label: 'Roles & Teams' },
          { k: 'projects', label: `Projects (${(data.projects || []).length})` },
          { k: 'assignments', label: `Assignments & Reassign (${sum.total})` },
          { k: 'activity', label: `Activity (${(data.activity || []).length})` },
        ].map((t) => (
          <button
            key={t.k}
            type="button"
            role="tab"
            aria-selected={tab === t.k}
            onClick={() => setTab(t.k as any)}
            className={`border-b-2 px-3 py-2 text-sm font-medium ${tab === t.k ? 'border-primary text-primary' : 'border-transparent text-fg-secondary hover:text-fg'}`}
          >
            {t.label}
          </button>
        ))}
      </div>

      {tab === 'profile' ? (
        <Card className="p-5">
          <form onSubmit={saveProfile} className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <div>
              <Label htmlFor="ed-code">Employee Identifier</Label>
              <Input id="ed-code" value={isHidden('employee_code') ? 'Hidden' : form.employeeCode} disabled={isReadOnly('employee_code')} onChange={(e) => setField('employeeCode', e.target.value)} placeholder="EMP-001" />
            </div>
            <div>
              <Label htmlFor="ed-title">Designation</Label>
              <Input id="ed-title" value={isHidden('job_title') ? 'Hidden' : form.jobTitle} disabled={isReadOnly('job_title')} onChange={(e) => setField('jobTitle', e.target.value)} placeholder="Senior Engineer" />
            </div>
            <div>
              <Label htmlFor="ed-emp">Employment Status / Type</Label>
              <select id="ed-emp" value={form.employmentType} onChange={(e) => setField('employmentType', e.target.value)} className="h-10 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
                <option value="full_time">Full-time</option><option value="part_time">Part-time</option><option value="contractor">Contractor</option>
                <option value="intern">Intern</option><option value="client">Client</option><option value="guest">Guest</option>
              </select>
            </div>
            <div>
              <Label htmlFor="ed-phone">Work Contact Phone</Label>
              <Input id="ed-phone" value={isHidden('phone') ? 'Hidden' : form.phone} disabled={isReadOnly('phone')} onChange={(e) => setField('phone', e.target.value)} placeholder="+91 ..." />
            </div>
            <div>
              <Label htmlFor="ed-loc">Work Location</Label>
              <Input id="ed-loc" value={isHidden('location') ? 'Hidden' : form.location} disabled={isReadOnly('location')} onChange={(e) => setField('location', e.target.value)} placeholder="Bengaluru / Remote" />
            </div>
            <div>
              <Label htmlFor="ed-tz">Time Zone</Label>
              <Input id="ed-tz" value={isHidden('timezone') ? 'Hidden' : form.timezone} disabled={isReadOnly('timezone')} onChange={(e) => setField('timezone', e.target.value)} placeholder="Asia/Kolkata" />
            </div>
            <div>
              <Label htmlFor="ed-dept">Department</Label>
              <select id="ed-dept" value={form.departmentId} onChange={(e) => setField('departmentId', e.target.value)} className="h-10 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
                <option value="">Unassigned</option>
                {depts.map((d) => <option key={d.id} value={d.id}>{d.name} ({d.code})</option>)}
              </select>
            </div>
            <div>
              <Label htmlFor="ed-mgr">Reporting Manager</Label>
              <select id="ed-mgr" value={form.managerUserId} onChange={(e) => setField('managerUserId', e.target.value)} className="h-10 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
                <option value="">None</option>
                {members.filter((m) => m.userId !== id && m.status === 'active').map((m) => <option key={m.userId} value={m.userId}>{m.fullName}</option>)}
              </select>
            </div>
            <div>
              <Label htmlFor="ed-join">Joining Date</Label>
              <Input id="ed-join" type="date" value={form.joinedOn} onChange={(e) => setField('joinedOn', e.target.value)} />
            </div>
            <div className="sm:col-span-2 lg:col-span-3 flex items-center gap-3 pt-2">
              <Button type="submit" size="sm" disabled={saving || !dirty}>{saving ? 'Saving…' : 'Save Employee Profile'}</Button>
              {dirty ? <Button type="button" size="sm" variant="secondary" onClick={loadAll}>Discard Changes</Button> : null}
              <span className="text-xs text-fg-muted">Account status: {p.accountStatus}</span>
            </div>
          </form>
        </Card>
      ) : null}

      {tab === 'roles' ? (
        <div className="grid gap-4 md:grid-cols-2">
          <Card className="p-5 space-y-3">
            <h2 className="flex items-center gap-2 font-semibold text-fg"><Shield className="h-4 w-4 text-primary" /> Organization Roles</h2>
            <div className="space-y-2">
              <Label htmlFor="ed-primary-role">Primary role</Label>
              <select
                id="ed-primary-role"
                value={p.roleKey}
                disabled={p.roleKey === 'owner'}
                onChange={async (e) => {
                  setErr('');
                  try { await phase3Api.changeMemberRole(id, e.target.value); setMsg('Primary role updated.'); await loadAll(); }
                  catch (e2: any) { setErr(e2.message); }
                }}
                className="h-10 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg"
              >
                {roles.map((r) => <option key={r.id} value={r.key}>{r.name}</option>)}
              </select>
            </div>
            <div className="space-y-2 pt-2">
              <p className="text-xs font-medium text-fg-muted">Assigned roles (primary + secondary)</p>
              <div className="flex flex-wrap gap-2">
                {(data.roles || []).map((r: any) => (
                  <span key={r.roleKey} className="inline-flex items-center gap-1.5 rounded-full border border-border bg-surface-secondary px-2.5 py-1 text-xs text-fg">
                    {r.roleName} {r.isPrimary ? '(Primary)' : (
                      <button type="button" aria-label={`Remove ${r.roleName}`} onClick={async () => {
                        setErr('');
                        try { await phase3Api.removeSecondaryRole(id, r.roleKey); setMsg('Secondary role removed.'); await loadAll(); }
                        catch (e2: any) { setErr(e2.message); }
                      }} className="text-fg-muted hover:text-critical">×</button>
                    )}
                  </span>
                ))}
              </div>
              <div className="flex gap-2 pt-2">
                <select value={secRoleKey} onChange={(e) => setSecRoleKey(e.target.value)} className="h-9 flex-1 rounded-md border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                  <option value="">Add secondary role…</option>
                  {roles.filter((r) => r.key !== 'owner').map((r) => <option key={r.id} value={r.key}>{r.name}</option>)}
                </select>
                <Button size="sm" disabled={!secRoleKey} onClick={async () => {
                  setErr('');
                  try { await phase3Api.assignSecondaryRole(id, secRoleKey); setSecRoleKey(''); setMsg('Secondary role assigned.'); await loadAll(); }
                  catch (e2: any) { setErr(e2.message); }
                }}>Assign</Button>
              </div>
            </div>
          </Card>

          <Card className="p-5 space-y-3">
            <h2 className="flex items-center gap-2 font-semibold text-fg"><Users className="h-4 w-4 text-primary" /> Team Memberships</h2>
            <div className="space-y-2">
              {(data.teams || []).map((t: any) => (
                <div key={t.teamId} className="flex items-center justify-between rounded-md border border-border p-2.5 text-sm">
                  <span>{t.name} <Badge tone="neutral">{t.key}</Badge> <Badge tone="info">{t.teamRole}</Badge></span>
                  <Button size="sm" variant="ghost" onClick={async () => { await phase3Api.removeTeamMember(t.teamId, id); await loadAll(); }}>Remove</Button>
                </div>
              ))}
              {(data.teams || []).length === 0 ? <p className="text-xs text-fg-muted">Not assigned to any team yet.</p> : null}
            </div>
            <div className="flex gap-2 pt-2">
              <select value={addTeamId} onChange={(e) => setAddTeamId(e.target.value)} className="h-9 flex-1 rounded-md border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                <option value="">Assign to team…</option>
                {teams.map((t) => <option key={t.id} value={t.id}>{t.name} ({t.key})</option>)}
              </select>
              <Button size="sm" disabled={!addTeamId} onClick={async () => { await phase3Api.addTeamMember(addTeamId, id, 'member'); setAddTeamId(''); setMsg('Added to team.'); await loadAll(); }}>Add</Button>
            </div>
          </Card>
        </div>
      ) : null}

      {tab === 'projects' ? (
        <Card className="p-5 space-y-3">
          <div className="flex items-center justify-between">
            <h2 className="font-semibold text-fg">Assigned &amp; Led Projects</h2>
            <Link to="/admin/project-roles"><Button size="sm" variant="secondary">Manage Project Roles</Button></Link>
          </div>
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {(data.projects || []).map((pr: any) => (
              <Card key={pr.id} className="p-4 space-y-1">
                <Link to={`/projects/${pr.key}`} className="font-semibold text-primary hover:underline">{pr.name}</Link>
                <div className="flex flex-wrap gap-1.5"><Badge tone="neutral">{pr.key}</Badge><Badge tone="info">{pr.status}</Badge>{pr.isLead ? <Badge tone="warning">Project Lead</Badge> : null}{pr.projectRole ? <Badge tone="success">{pr.projectRole}</Badge> : null}</div>
              </Card>
            ))}
            {(data.projects || []).length === 0 ? <p className="text-sm text-fg-muted">No project memberships or ownership yet.</p> : null}
          </div>
        </Card>
      ) : null}

      {tab === 'assignments' ? (
        <div className="space-y-4">
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-4 lg:grid-cols-7">
            {[
              ['Total', sum.total], ['Open', sum.open], ['In Progress', sum.inProgress],
              ['Bugs', sum.bugs], ['Overdue', sum.overdue], ['Blocked', sum.blocked], ['Projects Led', sum.projectOwnershipCount],
            ].map(([label, val]) => (
              <Card key={String(label)} className="p-3">
                <p className="text-xs text-fg-muted">{label}</p>
                <p className="text-lg font-semibold text-fg">{val}</p>
              </Card>
            ))}
          </div>

          {(assignments?.ledProjects || []).length > 0 ? (
            <Card className="p-4 space-y-3">
              <h3 className="text-sm font-semibold text-fg">Transfer Project Ownership</h3>
              {assignments.ledProjects.map((lp: any) => (
                <div key={lp.id} className="flex flex-wrap items-center justify-between gap-2 text-sm">
                  <span>{lp.name} <Badge tone="neutral">{lp.key}</Badge></span>
                  <select aria-label={`New lead for ${lp.key}`} value={leadTransfers[lp.id] || ''} onChange={(e) => setLeadTransfers({ ...leadTransfers, [lp.id]: e.target.value })} className="h-9 rounded-md border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                    <option value="">Keep current lead</option>
                    <option value="__UNASSIGN__">Leave unassigned</option>
                    {repl.map((r) => <option key={r.userId} value={r.userId}>{r.displayName} ({r.roleName})</option>)}
                  </select>
                </div>
              ))}
            </Card>
          ) : null}

          <Card className="p-4 space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex flex-wrap gap-2">
                <select aria-label="Filter by project" value={projFilter} onChange={(e) => setProjFilter(e.target.value)} className="h-9 rounded-md border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                  <option value="">All projects</option>
                  {projectOptions.map(([pid, label]) => <option key={pid} value={pid}>{label}</option>)}
                </select>
                <select aria-label="Filter by status" value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)} className="h-9 rounded-md border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                  <option value="">All statuses</option>
                  <option value="todo">To Do</option><option value="in_progress">In Progress</option><option value="review">Review / QA</option><option value="done">Done</option>
                </select>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <select aria-label="Bulk replacement employee" value={bulkTarget} onChange={(e) => setBulkTarget(e.target.value)} className="h-9 rounded-md border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                  <option value="">Select replacement…</option>
                  <option value="__UNASSIGN__">Leave unassigned</option>
                  {repl.map((r) => <option key={r.userId} value={r.userId}>{r.displayName}</option>)}
                </select>
                <Button size="sm" variant="secondary" disabled={filteredItems.length === 0} onClick={() => {
                  const allSelected = filteredItems.every((w) => selectedItems[w.id]);
                  const next: Record<string, boolean> = { ...selectedItems };
                  for (const w of filteredItems) next[w.id] = !allSelected;
                  setSelectedItems(next);
                }}>Select All Eligible</Button>
                <Button size="sm" disabled={selectedList.length === 0 && proposedTransfers.length === 0} onClick={() => setPreviewOpen(true)}>
                  <RefreshCcw className="h-3.5 w-3.5" /> Preview Reassignment ({selectedList.length + proposedTransfers.length})
                </Button>
              </div>
            </div>

            {previewOpen ? (
              <div className="rounded-md border border-primary/40 bg-primary-soft p-3 text-xs text-fg space-y-2">
                <p className="font-semibold">Confirm proposed reassignment ({selectedList.length} work item(s), {proposedTransfers.length} project lead transfer(s)):</p>
                <p className="text-fg-secondary">Validated against active internal members of this organization. Historical reporter authorship, comments, and audit trail remain unchanged.</p>
                <div className="flex gap-2">
                  <Button size="sm" disabled={saving} onClick={confirmReassign}>Confirm &amp; Execute Reassignment</Button>
                  <Button size="sm" variant="secondary" onClick={() => setPreviewOpen(false)}>Cancel</Button>
                </div>
              </div>
            ) : null}

            <div className="overflow-x-auto">
              <table className="w-full text-left text-sm">
                <thead className="border-b border-border bg-surface-secondary text-xs uppercase text-fg-muted">
                  <tr><th className="p-2.5 w-8">Sel</th><th className="p-2.5">Key</th><th className="p-2.5">Summary</th><th className="p-2.5">Status</th><th className="p-2.5">Flags</th><th className="p-2.5">Target Employee</th></tr>
                </thead>
                <tbody>
                  {filteredItems.map((w) => (
                    <tr key={w.id} className="border-b border-border">
                      <td className="p-2.5"><input type="checkbox" aria-label={`Select ${w.key}`} checked={Boolean(selectedItems[w.id])} onChange={(e) => setSelectedItems({ ...selectedItems, [w.id]: e.target.checked })} /></td>
                      <td className="p-2.5 font-mono text-xs">{w.key}</td>
                      <td className="p-2.5 text-fg">{w.summary}</td>
                      <td className="p-2.5"><Badge tone="neutral">{w.statusName}</Badge></td>
                      <td className="p-2.5 flex gap-1 flex-wrap">
                        {w.workTypeKey === 'bug' ? <Badge tone="critical">Bug</Badge> : null}
                        {w.isOverdue ? <Badge tone="warning">Overdue</Badge> : null}
                        {w.isBlocked ? <Badge tone="critical">Blocked</Badge> : null}
                      </td>
                      <td className="p-2.5">
                        <select aria-label={`Reassign target for ${w.key}`} value={rowTargets[w.id] ?? bulkTarget} onChange={(e) => setRowTargets({ ...rowTargets, [w.id]: e.target.value })} className="h-8 rounded border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                          <option value="__UNASSIGN__">Leave unassigned</option>
                          {repl.map((r) => <option key={r.userId} value={r.userId}>{r.displayName}</option>)}
                        </select>
                      </td>
                    </tr>
                  ))}
                  {filteredItems.length === 0 ? <tr><td colSpan={6} className="p-6 text-center text-fg-muted">No matching work items assigned.</td></tr> : null}
                </tbody>
              </table>
            </div>
          </Card>
        </div>
      ) : null}

      {tab === 'activity' ? (
        <Card className="p-4">
          <div className="space-y-2">
            {(data.activity || []).map((a: any) => (
              <div key={a.id} className="flex flex-wrap items-center justify-between gap-2 border-b border-border py-2 text-xs last:border-0">
                <span><strong>{a.actorName}</strong> · <code className="font-mono">{a.action}</code> <Badge tone={a.outcome === 'allowed' ? 'success' : 'critical'}>{a.outcome}</Badge></span>
                <span className="text-fg-muted">{new Date(a.createdAt).toLocaleString()}</span>
              </div>
            ))}
            {(data.activity || []).length === 0 ? <p className="text-sm text-fg-muted">No authorized audit activity recorded for this member yet.</p> : null}
          </div>
        </Card>
      ) : null}
    </div>
  );
}

// Section 3: Complete Department Management UI
export function DepartmentManagementPage() {
  const [depts, setDepts] = useState<any[]>([]);
  const [members, setMembers] = useState<any[]>([]);
  const [showArchived, setShowArchived] = useState(false);
  const [form, setForm] = useState({ code: '', name: '', description: '' });
  const [selected, setSelected] = useState<any>(null);
  const [edit, setEdit] = useState({ name: '', description: '', managerUserId: '' });
  const [assignUser, setAssignUser] = useState('');
  const [impact, setImpact] = useState<any>(null);
  const [reassignDept, setReassignDept] = useState('');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const load = async () => {
    const [d, m] = await Promise.all([
      phase3Api.departments(showArchived).catch(() => []),
      phase3Api.employees('', 'active').catch(() => []),
    ]);
    setDepts(d);
    setMembers(m);
  };
  useEffect(() => { void load(); }, [showArchived]);

  const openDetail = async (id: string) => {
    const det = await phase3Api.departmentDetail(id);
    setSelected(det);
    setEdit({ name: det.name || '', description: det.description || '', managerUserId: det.managerUserId || '' });
    setImpact(null);
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Building2 className="h-5 w-5 text-primary" /> Department Management</h1>
          <p className="text-sm text-fg-secondary">Create, edit, assign managers/members, preview archive impact, archive, and restore departments.</p>
        </div>
        <label className="flex items-center gap-2 text-sm text-fg-secondary">
          <input type="checkbox" checked={showArchived} onChange={(e) => setShowArchived(e.target.checked)} /> Show archived
        </label>
      </div>
      {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}

      <Card className="flex flex-wrap gap-2 p-4">
        <Input placeholder="CODE (e.g. ENG)" value={form.code} onChange={(e) => setForm({ ...form, code: e.target.value.toUpperCase() })} className="w-36" />
        <Input placeholder="Department name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} className="min-w-[180px] flex-1" />
        <Input placeholder="Description" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} className="min-w-[180px] flex-1" />
        <Button size="sm" onClick={async () => {
          setErr(''); setMsg('');
          try { await phase3Api.createDepartment(form); setForm({ code: '', name: '', description: '' }); setMsg('Department created.'); await load(); }
          catch (e2: any) { setErr(e2.message); }
        }}>Add Department</Button>
      </Card>

      <div className="grid gap-4 lg:grid-cols-3">
        <div className="space-y-2 lg:col-span-2">
          <div className="grid gap-3 sm:grid-cols-2">
            {depts.map((d) => (
              <Card key={d.id} className={`p-4 space-y-2 cursor-pointer ${selected?.id === d.id ? 'border-primary' : ''}`} onClick={() => openDetail(d.id)}>
                <div className="flex items-center justify-between gap-2">
                  <span className="font-semibold text-fg">{d.name}</span>
                  <div className="flex gap-1"><Badge tone="neutral">{d.code}</Badge><Badge tone={d.isArchived ? 'warning' : 'success'}>{d.isArchived ? 'Archived' : 'Active'}</Badge></div>
                </div>
                <p className="text-xs text-fg-secondary">{d.description || 'No description'}</p>
                <p className="text-xs text-fg-muted">Manager: {d.managerName || 'Unassigned'} · Members: {d.memberCount ?? 0}</p>
              </Card>
            ))}
            {depts.length === 0 ? <Card className="p-6 text-sm text-fg-muted sm:col-span-2">No departments found. Create your first department above.</Card> : null}
          </div>
        </div>

        <Card className="p-4 space-y-3 h-fit">
          {!selected ? (
            <p className="text-sm text-fg-muted">Select a department to view details, edit inline, assign members, or archive safely.</p>
          ) : (
            <>
              <div className="flex items-center justify-between">
                <h2 className="font-semibold text-fg">{selected.name}</h2>
                <Badge tone={selected.isArchived ? 'warning' : 'success'}>{selected.isArchived ? 'Archived' : 'Active'}</Badge>
              </div>
              {!selected.isArchived ? (
                <div className="space-y-2">
                  <div><Label htmlFor="dep-name">Name</Label><Input id="dep-name" value={edit.name} onChange={(e) => setEdit({ ...edit, name: e.target.value })} /></div>
                  <div><Label htmlFor="dep-desc">Description</Label><Input id="dep-desc" value={edit.description} onChange={(e) => setEdit({ ...edit, description: e.target.value })} /></div>
                  <div>
                    <Label htmlFor="dep-mgr">Department Manager</Label>
                    <select id="dep-mgr" value={edit.managerUserId} onChange={(e) => setEdit({ ...edit, managerUserId: e.target.value })} className="h-9 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                      <option value="">Unassigned</option>
                      {members.map((m) => <option key={m.userId} value={m.userId}>{m.fullName}</option>)}
                    </select>
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <Button size="sm" onClick={async () => {
                      setErr(''); setMsg('');
                      try { await phase3Api.updateDepartment(selected.id, edit); setMsg('Department updated.'); await load(); await openDetail(selected.id); }
                      catch (e2: any) { setErr(e2.message); }
                    }}>Save Changes</Button>
                    <Button size="sm" variant="secondary" onClick={async () => { setImpact(await phase3Api.deptArchiveImpact(selected.id)); }}>Archive…</Button>
                  </div>
                </div>
              ) : (
                <Button size="sm" onClick={async () => {
                  setErr('');
                  try { await phase3Api.restoreDepartment(selected.id); setMsg('Department restored.'); await load(); await openDetail(selected.id); }
                  catch (e2: any) { setErr(e2.message); }
                }}><CheckCircle2 className="h-3.5 w-3.5" /> Restore Department</Button>
              )}

              {impact ? (
                <div className="rounded-md border border-warning/50 bg-surface-secondary p-3 text-xs space-y-2">
                  <p className="font-semibold text-fg">Archive impact: {impact.affectedCount} affected employee(s)</p>
                  <select aria-label="Reassign affected employees to department" value={reassignDept} onChange={(e) => setReassignDept(e.target.value)} className="h-8 w-full rounded border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                    <option value="">Leave unassigned</option>
                    {(impact.alternativeDepartments || []).map((a: any) => <option key={a.id} value={a.id}>Move to {a.name} ({a.code})</option>)}
                  </select>
                  <div className="flex gap-2">
                    <Button size="sm" onClick={async () => {
                      setErr('');
                      try { await phase3Api.archiveDepartment(selected.id, reassignDept); setMsg('Department archived.'); setImpact(null); setSelected(null); await load(); }
                      catch (e2: any) { setErr(e2.message); }
                    }}>Confirm Archive</Button>
                    <Button size="sm" variant="secondary" onClick={() => setImpact(null)}>Cancel</Button>
                  </div>
                </div>
              ) : null}

              <div className="border-t border-border pt-3 space-y-2">
                <p className="text-xs font-semibold text-fg">Members ({selected.memberCount})</p>
                {!selected.isArchived ? (
                  <div className="flex gap-1.5">
                    <select value={assignUser} onChange={(e) => setAssignUser(e.target.value)} className="h-8 flex-1 rounded border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                      <option value="">Assign employee…</option>
                      {members.map((m) => <option key={m.userId} value={m.userId}>{m.fullName}</option>)}
                    </select>
                    <Button size="sm" disabled={!assignUser} onClick={async () => { await phase3Api.assignDeptMember(selected.id, assignUser); setAssignUser(''); await load(); await openDetail(selected.id); }}>Add</Button>
                  </div>
                ) : null}
                {(selected.members || []).map((m: any) => (
                  <div key={m.userId} className="flex items-center justify-between text-xs py-1">
                    <Link to={`/people/employees/${m.userId}`} className="text-primary hover:underline">{m.displayName}</Link>
                    {!selected.isArchived ? <button type="button" onClick={async () => { await phase3Api.removeDeptMember(selected.id, m.userId); await load(); await openDetail(selected.id); }} className="text-fg-muted hover:text-critical"><Trash2 className="h-3.5 w-3.5" /></button> : null}
                  </div>
                ))}
              </div>
            </>
          )}
        </Card>
      </div>
    </div>
  );
}

// Section 4: Complete Team Management UI
export function TeamManagementPage() {
  const [teams, setTeams] = useState<any[]>([]);
  const [depts, setDepts] = useState<any[]>([]);
  const [members, setMembers] = useState<any[]>([]);
  const [q, setQ] = useState('');
  const [deptFilter, setDeptFilter] = useState('');
  const [sort, setSort] = useState('name');
  const [showArchived, setShowArchived] = useState(false);
  const [page, setPage] = useState(1);
  const [form, setForm] = useState({ key: '', name: '', description: '' });
  const [selected, setSelected] = useState<any>(null);
  const [edit, setEdit] = useState({ name: '', description: '', leadUserId: '', departmentId: '' });
  const [addUid, setAddUid] = useState('');
  const [addRole, setAddRole] = useState<'member' | 'lead'>('member');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const pageSize = 6;

  const load = async () => {
    const [t, d, m] = await Promise.all([
      phase3Api.teams({ includeArchived: showArchived, q, departmentId: deptFilter, sort }).catch(() => []),
      phase3Api.departments(false).catch(() => []),
      phase3Api.employees('', 'active').catch(() => []),
    ]);
    setTeams(t);
    setDepts(d);
    setMembers(m);
  };
  useEffect(() => { void load(); setPage(1); }, [q, deptFilter, sort, showArchived]);

  const openDetail = async (id: string) => {
    const det = await phase3Api.teamDetail(id);
    setSelected(det);
    setEdit({ name: det.name || '', description: det.description || '', leadUserId: det.leadUserId || '', departmentId: det.departmentId || '' });
  };

  const paged = teams.slice((page - 1) * pageSize, page * pageSize);
  const pages = Math.max(1, Math.ceil(teams.length / pageSize));

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Users className="h-5 w-5 text-primary" /> Team Management</h1>
          <p className="text-sm text-fg-secondary">Search, filter, assign department/lead, manage team members, archive, and restore teams.</p>
        </div>
        <label className="flex items-center gap-2 text-sm text-fg-secondary">
          <input type="checkbox" checked={showArchived} onChange={(e) => setShowArchived(e.target.checked)} /> Show archived
        </label>
      </div>
      {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}

      <Card className="flex flex-wrap gap-2 p-4">
        <Input placeholder="KEY (e.g. PLAT)" value={form.key} onChange={(e) => setForm({ ...form, key: e.target.value.toUpperCase() })} className="w-36" />
        <Input placeholder="Team name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} className="min-w-[180px] flex-1" />
        <Input placeholder="Description" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} className="min-w-[180px] flex-1" />
        <Button size="sm" onClick={async () => {
          setErr(''); setMsg('');
          try { await phase3Api.createTeam(form); setForm({ key: '', name: '', description: '' }); setMsg('Team created.'); await load(); }
          catch (e2: any) { setErr(e2.message); }
        }}>Add Team</Button>
      </Card>

      <div className="flex flex-wrap gap-2">
        <Input placeholder="Search teams…" value={q} onChange={(e) => setQ(e.target.value)} className="max-w-xs" />
        <select aria-label="Filter teams by department" value={deptFilter} onChange={(e) => setDeptFilter(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          <option value="">All departments</option>
          {depts.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
        </select>
        <select aria-label="Sort teams" value={sort} onChange={(e) => setSort(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          <option value="name">Sort: Name</option><option value="key">Sort: Key</option><option value="members">Sort: Members</option><option value="recent">Sort: Recent</option>
        </select>
      </div>

      <div className="grid gap-4 lg:grid-cols-3">
        <div className="space-y-3 lg:col-span-2">
          <div className="grid gap-3 sm:grid-cols-2">
            {paged.map((t) => (
              <Card key={t.id} className={`p-4 space-y-1.5 cursor-pointer ${selected?.id === t.id ? 'border-primary' : ''}`} onClick={() => openDetail(t.id)}>
                <div className="flex items-center justify-between gap-2">
                  <span className="font-semibold text-fg">{t.name}</span>
                  <div className="flex gap-1"><Badge tone="neutral">{t.key}</Badge><Badge tone={t.isArchived ? 'warning' : 'success'}>{t.isArchived ? 'Archived' : 'Active'}</Badge></div>
                </div>
                <p className="text-xs text-fg-muted">Lead: {t.leadName || 'Unassigned'} · Dept: {t.departmentName || 'None'} · Members: {t.memberCount}</p>
              </Card>
            ))}
          </div>
          {pages > 1 ? (
            <div className="flex items-center gap-2 text-xs text-fg-secondary">
              <Button size="sm" variant="secondary" disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>Prev</Button>
              <span>Page {page} of {pages}</span>
              <Button size="sm" variant="secondary" disabled={page >= pages} onClick={() => setPage((p) => p + 1)}>Next</Button>
            </div>
          ) : null}
        </div>

        <Card className="p-4 space-y-3 h-fit">
          {!selected ? (
            <p className="text-sm text-fg-muted">Select a team to edit lead/department, add/remove members, archive, or restore.</p>
          ) : (
            <>
              <div className="flex items-center justify-between">
                <h2 className="font-semibold text-fg">{selected.name}</h2>
                <Badge tone={selected.isArchived ? 'warning' : 'success'}>{selected.isArchived ? 'Archived' : 'Active'}</Badge>
              </div>
              {!selected.isArchived ? (
                <div className="space-y-2">
                  <div><Label htmlFor="tm-name">Name</Label><Input id="tm-name" value={edit.name} onChange={(e) => setEdit({ ...edit, name: e.target.value })} /></div>
                  <div><Label htmlFor="tm-desc">Description</Label><Input id="tm-desc" value={edit.description} onChange={(e) => setEdit({ ...edit, description: e.target.value })} /></div>
                  <div>
                    <Label htmlFor="tm-lead">Team Lead</Label>
                    <select id="tm-lead" value={edit.leadUserId} onChange={(e) => setEdit({ ...edit, leadUserId: e.target.value })} className="h-9 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                      <option value="">Unassigned</option>
                      {members.map((m) => <option key={m.userId} value={m.userId}>{m.fullName}</option>)}
                    </select>
                  </div>
                  <div>
                    <Label htmlFor="tm-dept">Department</Label>
                    <select id="tm-dept" value={edit.departmentId} onChange={(e) => setEdit({ ...edit, departmentId: e.target.value })} className="h-9 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                      <option value="">None</option>
                      {depts.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
                    </select>
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <Button size="sm" onClick={async () => {
                      setErr(''); setMsg('');
                      try { await phase3Api.updateTeam(selected.id, edit); setMsg('Team updated.'); await load(); await openDetail(selected.id); }
                      catch (e2: any) { setErr(e2.message); }
                    }}>Save Changes</Button>
                    <Button size="sm" variant="secondary" onClick={async () => { await phase3Api.archiveTeam(selected.id); setMsg('Team archived.'); await load(); await openDetail(selected.id); }}>Archive</Button>
                  </div>
                </div>
              ) : (
                <Button size="sm" onClick={async () => { await phase3Api.restoreTeam(selected.id); setMsg('Team restored.'); await load(); await openDetail(selected.id); }}>Restore Team</Button>
              )}

              <div className="border-t border-border pt-3 space-y-2">
                <p className="text-xs font-semibold text-fg">Members ({selected.memberCount})</p>
                {!selected.isArchived ? (
                  <div className="flex gap-1.5">
                    <select value={addUid} onChange={(e) => setAddUid(e.target.value)} className="h-8 flex-1 rounded border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                      <option value="">Add member…</option>
                      {members.map((m) => <option key={m.userId} value={m.userId}>{m.fullName}</option>)}
                    </select>
                    <select value={addRole} onChange={(e) => setAddRole(e.target.value as any)} className="h-8 rounded border border-border-input bg-[var(--bg-input)] px-1 text-xs text-fg">
                      <option value="member">Member</option><option value="lead">Lead</option>
                    </select>
                    <Button size="sm" disabled={!addUid} onClick={async () => { await phase3Api.addTeamMember(selected.id, addUid, addRole); setAddUid(''); await load(); await openDetail(selected.id); }}>Add</Button>
                  </div>
                ) : null}
                {(selected.members || []).map((m: any) => (
                  <div key={m.userId} className="flex items-center justify-between text-xs py-1">
                    <span><Link to={`/people/employees/${m.userId}`} className="text-primary hover:underline">{m.displayName}</Link> <Badge tone="neutral">{m.teamRole}</Badge></span>
                    {!selected.isArchived ? <button type="button" onClick={async () => { await phase3Api.removeTeamMember(selected.id, m.userId); await load(); await openDetail(selected.id); }} className="text-fg-muted hover:text-critical"><Trash2 className="h-3.5 w-3.5" /></button> : null}
                  </div>
                ))}
              </div>
            </>
          )}
        </Card>
      </div>
    </div>
  );
}
