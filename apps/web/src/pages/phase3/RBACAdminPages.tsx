import { useEffect, useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import { Check, FolderKey, Lock, Minus, Shield } from 'lucide-react';
import { Alert, Badge, Button, Card, Input } from '@/components/ui';
import { apiClient } from '@/configuration/env';
import { ApiHttpError, phase3Api } from '@/services/phase3Api';

// Section 5: Field-Level Permission Editor (honest states matching PG17 constraint!)
export function FieldPermissionsEditorPage() {
  const [roles, setRoles] = useState<any[]>([]);
  const [catalog, setCatalog] = useState<any[]>([]);
  const [overrides, setOverrides] = useState<any[]>([]);
  const [roleKey, setRoleKey] = useState('developer');
  const [search, setSearch] = useState('');
  const [draft, setDraft] = useState<Record<string, string>>({});
  const [bulkVal, setBulkVal] = useState('');
  const [confirmSensitive, setConfirmSensitive] = useState(false);
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const load = async () => {
    const [r, c, fp] = await Promise.all([
      phase3Api.roles().catch(() => []),
      phase3Api.fieldCatalog().catch(() => []),
      phase3Api.fieldPermissions().catch(() => []),
    ]);
    setRoles(r);
    setCatalog(c);
    setOverrides(fp);
    setDraft({});
  };
  useEffect(() => { void load(); }, []);

  const currentMap = useMemo(() => {
    const m: Record<string, string> = {};
    for (const o of overrides) {
      if (o.roleKey === roleKey) m[`${o.resourceType}:${o.fieldName}`] = o.accessLevel;
    }
    return m;
  }, [overrides, roleKey]);

  const effectiveOf = (rt: string, fn: string) => draft[`${rt}:${fn}`] ?? currentMap[`${rt}:${fn}`] ?? 'inherited';
  const filtered = catalog.filter((f) => `${f.label} ${f.category} ${f.resourceType} ${f.fieldName}`.toLowerCase().includes(search.toLowerCase()));
  const categories = Array.from(new Set(filtered.map((f) => f.category)));
  const dirtyEntries = Object.entries(draft);
  const touchesSensitive = dirtyEntries.some(([k]) => {
    const [rt, fn] = k.split(':');
    return catalog.find((c) => c.resourceType === rt && c.fieldName === fn)?.sensitive;
  });

  const saveAll = async () => {
    setErr(''); setMsg('');
    try {
      const updates = dirtyEntries.map(([k, accessLevel]) => {
        const [resourceType = '', fieldName = ''] = k.split(':');
        return { roleKey, resourceType, fieldName, accessLevel };
      });
      await phase3Api.bulkFieldPermissions(updates);
      setMsg(`Saved ${updates.length} field permission rule(s) for role "${roleKey}". API responses and cache invalidated.`);
      setConfirmSensitive(false);
      await load();
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Unable to save field permissions.');
    }
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Lock className="h-5 w-5 text-primary" /> Field-Level Permission Editor</h1>
          <p className="text-sm text-fg-secondary">Enforced server-side on employee details, directory, work items, search, and internal comments. Hidden fields are omitted from JSON.</p>
        </div>
        <Link to="/admin/roles"><Button size="sm" variant="secondary">Back to Roles &amp; Matrix</Button></Link>
      </div>
      {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
      {dirtyEntries.length > 0 ? <Alert tone="warning" title="Unsaved changes">{dirtyEntries.length} pending change(s) for role <strong>{roleKey}</strong>.</Alert> : null}

      <Card className="flex flex-wrap items-center gap-2 p-4">
        <select aria-label="Select role for field permissions" value={roleKey} onChange={(e) => { setRoleKey(e.target.value); setDraft({}); }} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          {roles.filter((r) => r.key !== 'owner').map((r) => <option key={r.id} value={r.key}>{r.name} ({r.key})</option>)}
        </select>
        <Input placeholder="Search fields…" value={search} onChange={(e) => setSearch(e.target.value)} className="max-w-xs" />
        <select aria-label="Bulk access level" value={bulkVal} onChange={(e) => setBulkVal(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          <option value="">Bulk set visible fields…</option>
          <option value="inherited">Inherited (Default)</option>
          <option value="read_write">Editable (read_write)</option>
          <option value="read_only">Read-only (read_only)</option>
          <option value="hidden">Hidden (omitted from API)</option>
        </select>
        <Button size="sm" variant="secondary" disabled={!bulkVal} onClick={() => {
          const next = { ...draft };
          for (const f of filtered) {
            if (f.supported) next[`${f.resourceType}:${f.fieldName}`] = bulkVal;
          }
          setDraft(next);
          setBulkVal('');
        }}>Apply Bulk</Button>
        <div className="ml-auto flex gap-2">
          <Button size="sm" variant="secondary" disabled={dirtyEntries.length === 0} onClick={() => setDraft({})}>Cancel</Button>
          <Button size="sm" disabled={dirtyEntries.length === 0} onClick={() => (touchesSensitive ? setConfirmSensitive(true) : void saveAll())}>Save Rules</Button>
        </div>
      </Card>

      {confirmSensitive ? (
        <Card className="border-warning/60 bg-surface-secondary p-4 text-sm space-y-2">
          <p className="font-semibold text-fg">Confirm sensitive field permission change?</p>
          <p className="text-xs text-fg-secondary">One or more modified fields affect contact privacy, client visibility, or internal comments.</p>
          <div className="flex gap-2">
            <Button size="sm" onClick={saveAll}>Confirm &amp; Save</Button>
            <Button size="sm" variant="secondary" onClick={() => setConfirmSensitive(false)}>Cancel</Button>
          </div>
        </Card>
      ) : null}

      {categories.map((cat) => (
        <Card key={cat} className="overflow-x-auto">
          <div className="border-b border-border bg-surface-secondary px-4 py-2 text-xs font-semibold uppercase text-fg-muted">{cat}</div>
          <table className="w-full text-left text-sm">
            <thead className="border-b border-border text-xs text-fg-muted"><tr><th className="p-3">Field</th><th className="p-3">Resource</th><th className="p-3">Access Policy</th><th className="p-3">Effective Preview</th><th className="p-3">Action</th></tr></thead>
            <tbody>
              {filtered.filter((f) => f.category === cat).map((f) => {
                const key = `${f.resourceType}:${f.fieldName}`;
                const eff = effectiveOf(f.resourceType, f.fieldName);
                const hasOverride = Boolean(currentMap[key]);
                return (
                  <tr key={key} className="border-b border-border last:border-0">
                    <td className="p-3"><div className="font-medium text-fg">{f.label} {f.sensitive ? <Badge tone="warning">Sensitive</Badge> : null}</div><div className="font-mono text-xs text-fg-muted">{f.fieldName}</div></td>
                    <td className="p-3 text-xs text-fg-secondary">{f.resourceType}</td>
                    <td className="p-3">
                      {!f.supported ? (
                        <Badge tone="neutral">Deferred — {f.deferredPhase}</Badge>
                      ) : (
                        <select aria-label={`${f.label} permission`} value={eff} onChange={(e) => setDraft({ ...draft, [key]: e.target.value })} className="h-9 rounded border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
                          <option value="inherited">Inherited (role default)</option>
                          <option value="read_write">Editable (read_write)</option>
                          <option value="read_only">Read-only (read_only)</option>
                          <option value="hidden">Hidden (omitted from API)</option>
                        </select>
                      )}
                    </td>
                    <td className="p-3 text-xs">
                      {!f.supported ? <span className="text-fg-muted">Not enforced yet</span> : (
                        <Badge tone={eff === 'hidden' ? 'critical' : eff === 'read_only' ? 'warning' : eff === 'read_write' ? 'success' : 'neutral'}>
                          {eff === 'inherited' ? 'Inherited from role' : eff}
                        </Badge>
                      )}
                    </td>
                    <td className="p-3">
                      {f.supported && hasOverride ? (
                        <Button size="sm" variant="ghost" onClick={async () => { await phase3Api.resetFieldPermission(roleKey, f.resourceType, f.fieldName); await load(); }}>Reset</Button>
                      ) : null}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </Card>
      ))}
    </div>
  );
}

// Section 6: Project Role Editor
export function ProjectRolesEditorPage() {
  const [projects, setProjects] = useState<any[]>([]);
  const [projectId, setProjectId] = useState('');
  const [members, setMembers] = useState<any[]>([]);
  const [assignments, setAssignments] = useState<any[]>([]);
  const [search, setSearch] = useState('');
  const [roleFilter, setRoleFilter] = useState('');
  const [userId, setUserId] = useState('');
  const [projectRole, setProjectRole] = useState('developer');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  useEffect(() => {
    apiClient.listProjects({ pageSize: 100 }).then((r) => {
      setProjects(r.data || []);
      if (r.data?.[0]?.id) setProjectId(r.data[0].id);
    }).catch(() => {});
    phase3Api.employees('', 'active').then(setMembers).catch(() => {});
  }, []);

  const loadRoles = () => {
    if (projectId) phase3Api.projectRoles(projectId).then(setAssignments).catch((e) => setErr(e.message));
  };
  useEffect(() => { loadRoles(); }, [projectId]);

  const filtered = assignments.filter((a) => {
    if (roleFilter && a.projectRole !== roleFilter) return false;
    return `${a.displayName} ${a.email} ${a.orgRoleName || ''}`.toLowerCase().includes(search.toLowerCase());
  });

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><FolderKey className="h-5 w-5 text-primary" /> Project Role Editor</h1>
          <p className="text-sm text-fg-secondary">Assign project-scoped roles alongside organization roles with effective permission previews.</p>
        </div>
        <Link to="/admin/roles"><Button size="sm" variant="secondary">Back to Roles &amp; Matrix</Button></Link>
      </div>
      {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}

      <Card className="grid gap-3 p-4 sm:grid-cols-4">
        <select aria-label="Select project" value={projectId} onChange={(e) => setProjectId(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          {projects.map((p) => <option key={p.id} value={p.id}>{p.name} ({p.key})</option>)}
        </select>
        <select aria-label="Select employee" value={userId} onChange={(e) => setUserId(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          <option value="">Select member…</option>
          {members.map((m) => <option key={m.userId} value={m.userId}>{m.fullName} ({m.roleName})</option>)}
        </select>
        <select aria-label="Select project role" value={projectRole} onChange={(e) => setProjectRole(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          {['lead', 'manager', 'developer', 'qa', 'viewer', 'client', 'guest'].map((r) => <option key={r} value={r}>{r}</option>)}
        </select>
        <Button size="sm" disabled={!projectId || !userId} onClick={async () => {
          setErr(''); setMsg('');
          try { await phase3Api.saveProjectRole(projectId, { userId, projectRole }); setMsg('Project role saved.'); setUserId(''); loadRoles(); }
          catch (e2: any) { setErr(e2.message); }
        }}>Assign Project Role</Button>
      </Card>

      <div className="flex flex-wrap gap-2">
        <Input placeholder="Search project members…" value={search} onChange={(e) => setSearch(e.target.value)} className="max-w-xs" />
        <select aria-label="Filter by project role" value={roleFilter} onChange={(e) => setRoleFilter(e.target.value)} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          <option value="">All project roles</option>
          {['lead', 'manager', 'developer', 'qa', 'viewer', 'client', 'guest'].map((r) => <option key={r} value={r}>{r}</option>)}
        </select>
      </div>

      <Card className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-border bg-surface-secondary text-xs uppercase text-fg-muted">
            <tr><th className="p-3">Member</th><th className="p-3">Org Role (Inherited)</th><th className="p-3">Project Role</th><th className="p-3">Effective Project Permissions</th><th className="p-3">Actions</th></tr>
          </thead>
          <tbody>
            {filtered.map((a) => (
              <tr key={a.userId} className="border-b border-border last:border-0">
                <td className="p-3"><div className="font-medium text-fg">{a.displayName}</div><div className="text-xs text-fg-muted">{a.email}</div></td>
                <td className="p-3"><Badge tone="neutral">{a.orgRoleName || 'member'}</Badge></td>
                <td className="p-3"><Badge tone="info">{a.projectRole}</Badge></td>
                <td className="p-3"><div className="flex flex-wrap gap-1">{(a.effectivePermissions || []).map((pk: string) => <Badge key={pk} tone="success">{pk}</Badge>)}</div></td>
                <td className="p-3"><Button size="sm" variant="ghost" onClick={async () => { await phase3Api.deleteProjectRole(projectId, a.userId); setMsg('Project role removed.'); loadRoles(); }}>Remove</Button></td>
              </tr>
            ))}
            {filtered.length === 0 ? <tr><td colSpan={5} className="p-6 text-center text-fg-muted">No explicit project role overrides configured for this project yet.</td></tr> : null}
          </tbody>
        </table>
      </Card>
    </div>
  );
}

// Section 7: Live Database-Backed Role × Permission Matrix (zero hardcoded counts!)
export function RoleMatrixSection({ roles, permissions, onReload }: { roles: any[]; permissions: any[]; onReload: () => void }) {
  const [permQ, setPermQ] = useState('');
  const [modFilter, setModFilter] = useState('');
  const [editingRole, setEditingRole] = useState<string>('');
  const [draftPerms, setDraftPerms] = useState<string[]>([]);
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const modules = Array.from(new Set(permissions.map((p) => p.module))).sort();
  const filteredPerms = permissions.filter((p) => {
    if (modFilter && p.module !== modFilter) return false;
    return `${p.key} ${p.description} ${p.module}`.toLowerCase().includes(permQ.toLowerCase());
  });
  const totalGrants = roles.reduce((acc, r) => acc + (r.permissions || []).length, 0);

  const startEdit = (r: any) => {
    setEditingRole(r.key);
    setDraftPerms([...(r.permissions || [])]);
    setMsg(''); setErr('');
  };

  const toggleDraft = (pk: string) => {
    setDraftPerms((prev) => (prev.includes(pk) ? prev.filter((x) => x !== pk) : [...prev, pk]));
  };

  return (
    <Card className="p-4 space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h2 className="flex items-center gap-2 text-base font-semibold text-fg"><Shield className="h-4 w-4 text-primary" /> Live Role × Permission Matrix</h2>
          <p className="text-xs text-fg-muted">Loaded directly from PostgreSQL: <strong>{roles.length}</strong> roles · <strong>{permissions.length}</strong> permissions · <strong>{totalGrants}</strong> active grants</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Input placeholder="Search permissions…" value={permQ} onChange={(e) => setPermQ(e.target.value)} className="h-9 w-48" />
          <select aria-label="Filter permissions by module" value={modFilter} onChange={(e) => setModFilter(e.target.value)} className="h-9 rounded-md border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg">
            <option value="">All modules</option>
            {modules.map((m) => <option key={m} value={m}>{m}</option>)}
          </select>
        </div>
      </div>
      {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
      {editingRole ? (
        <Alert tone="warning" title={`Editing custom role: ${editingRole}`}>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span>{draftPerms.length} permission(s) selected. System templates remain read-only.</span>
            <div className="flex gap-2">
              <Button size="sm" onClick={async () => {
                setErr('');
                try { await phase3Api.updateCustomRolePermissions(editingRole, draftPerms); setMsg(`Updated permissions for ${editingRole}.`); setEditingRole(''); onReload(); }
                catch (e2: any) { setErr(e2.message); }
              }}>Save Matrix</Button>
              <Button size="sm" variant="secondary" onClick={() => setEditingRole('')}>Cancel</Button>
            </div>
          </div>
        </Alert>
      ) : null}

      {/* Desktop sticky-header matrix */}
      <div className="hidden md:block overflow-x-auto max-h-[480px] rounded-md border border-border">
        <table className="w-full text-left text-xs">
          <thead className="sticky top-0 z-10 bg-surface-secondary border-b border-border">
            <tr>
              <th className="sticky left-0 z-20 bg-surface-secondary p-2.5 font-semibold text-fg">Permission</th>
              {roles.map((r) => (
                <th key={r.id} className="p-2 text-center font-medium text-fg-secondary whitespace-nowrap">
                  <div>{r.key}</div>
                  {r.isCustom ? <button type="button" onClick={() => startEdit(r)} className="text-[10px] text-primary underline">edit</button> : null}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {filteredPerms.map((p) => (
              <tr key={p.key} className="border-b border-border last:border-0">
                <td className="sticky left-0 bg-surface p-2.5 font-mono text-fg whitespace-nowrap" title={p.description}>
                  <div>{p.key}</div>
                  <div className="font-sans text-[10px] text-fg-muted">{p.module}</div>
                </td>
                {roles.map((r) => {
                  const isEditingThis = editingRole === r.key;
                  const active = isEditingThis ? draftPerms.includes(p.key) : (r.permissions || []).includes(p.key);
                  return (
                    <td key={r.id} className="p-2 text-center">
                      {isEditingThis ? (
                        <input type="checkbox" aria-label={`${r.key} ${p.key}`} checked={active} onChange={() => toggleDraft(p.key)} />
                      ) : active ? (
                        <Check className="mx-auto h-3.5 w-3.5 text-success" aria-label="Granted" />
                      ) : (
                        <Minus className="mx-auto h-3.5 w-3.5 text-fg-muted/40" aria-label="Denied" />
                      )}
                    </td>
                  );
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* Mobile readable alternative */}
      <div className="space-y-2 md:hidden">
        {roles.map((r) => (
          <details key={r.id} className="rounded-md border border-border p-3">
            <summary className="cursor-pointer font-semibold text-sm text-fg">
              {r.name} <span className="text-xs font-normal text-fg-muted">({(r.permissions || []).length})</span>
            </summary>
            <div className="mt-2 flex flex-wrap gap-1">
              {(r.permissions || []).map((pk: string) => <Badge key={pk} tone="success">{pk}</Badge>)}
            </div>
          </details>
        ))}
      </div>
    </Card>
  );
}
