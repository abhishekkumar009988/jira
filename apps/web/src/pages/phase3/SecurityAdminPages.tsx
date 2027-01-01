import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { Building2, KeyRound, Mail, Shield, Trash2, UserPlus, Users } from 'lucide-react';
import { Alert, Badge, Button, Card, Input, Label } from '@/components/ui';
import { ApiHttpError, phase3Api } from '@/services/phase3Api';
import { RoleMatrixSection } from '@/pages/phase3/RBACAdminPages';

// 25. Security Settings
export function SecuritySettingsPage() {
  const [sec, setSec] = useState<any>(null);
  const [pw, setPw] = useState({ currentPassword: '', newPassword: '', confirmPassword: '' });
  const [em, setEm] = useState({ newEmail: '', currentPassword: '' });
  const [confirmDisableMfa, setConfirmDisableMfa] = useState(false);
  const [regenCodes, setRegenCodes] = useState<string[]>([]);
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const load = () => phase3Api.securitySummary().then(setSec).catch((e) => setErr(e.message));
  useEffect(() => { load(); }, []);

  const changePw = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr(''); setMsg('');
    try {
      await phase3Api.changePassword(pw);
      setMsg('Password updated and other sessions revoked.');
      setPw({ currentPassword: '', newPassword: '', confirmPassword: '' });
      load();
    } catch (e2) { setErr(e2 instanceof ApiHttpError ? e2.message : 'Failed'); }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold text-fg">Security Settings</h1>
          <p className="text-sm text-fg-secondary">Manage your passphrase, MFA, passkeys, sessions, and connected accounts.</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Link to="/settings/devices"><Button variant="secondary" size="sm">Active Devices</Button></Link>
          <Link to="/settings/login-history"><Button variant="secondary" size="sm">Login History</Button></Link>
          <Link to="/settings/connected-accounts"><Button variant="secondary" size="sm">Connected Accounts</Button></Link>
        </div>
      </div>
      {msg ? <Alert tone="success" title="Updated">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Security notice">{err}</Alert> : null}

      <div className="grid gap-4 md:grid-cols-2">
        <Card className="p-5 space-y-3">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2 font-semibold text-fg"><Shield className="h-4 w-4 text-primary" /> Two-Factor Authentication (TOTP)</div>
            <Badge tone={sec?.mfaEnabled ? 'success' : 'warning'}>{sec?.mfaEnabled ? 'Enabled' : 'Disabled'}</Badge>
          </div>
          <p className="text-sm text-fg-secondary">Remaining unused recovery codes: <strong>{sec?.recoveryCodesRemaining ?? 0}</strong></p>
          <div className="flex flex-wrap gap-2">
            <Link to="/mfa/enroll"><Button size="sm">{sec?.mfaEnabled ? 'Re-enroll Authenticator' : 'Enable Authenticator'}</Button></Link>
            {sec?.mfaEnabled ? (
              <>
                <Button variant="secondary" size="sm" onClick={async () => {
                  setErr('');
                  try { const r = await phase3Api.regenerateCodes(); setRegenCodes(r.recoveryCodes); setMsg('Recovery codes regenerated.'); load(); }
                  catch (e2: any) { setErr(e2.message); }
                }}>Regenerate Codes</Button>
                <Button variant="ghost" size="sm" onClick={() => setConfirmDisableMfa(true)}>Disable MFA</Button>
              </>
            ) : null}
          </div>
          {confirmDisableMfa ? (
            <div className="rounded-md border border-critical/40 bg-critical-soft p-3 text-xs text-critical-fg space-y-2">
              <p><strong>Confirm disabling MFA?</strong> This lowers account security and invalidates all recovery codes.</p>
              <div className="flex gap-2">
                <Button size="sm" onClick={async () => {
                  setErr('');
                  try { await phase3Api.mfaDisable(); setMsg('MFA disabled.'); setConfirmDisableMfa(false); load(); }
                  catch (e2: any) { setErr(e2.message); setConfirmDisableMfa(false); }
                }}>Yes, Disable MFA</Button>
                <Button size="sm" variant="secondary" onClick={() => setConfirmDisableMfa(false)}>Cancel</Button>
              </div>
            </div>
          ) : null}
          {regenCodes.length > 0 ? (
            <div className="grid grid-cols-2 gap-1.5 rounded border border-border bg-surface-secondary p-2 font-mono text-xs">
              {regenCodes.map((c) => <div key={c}>{c}</div>)}
            </div>
          ) : null}
        </Card>

        <Card className="p-5 space-y-3">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2 font-semibold text-fg"><KeyRound className="h-4 w-4 text-primary" /> Passkeys (WebAuthn)</div>
            <Badge tone="neutral">{sec?.passkeys?.length ?? 0} registered</Badge>
          </div>
          <Link to="/passkeys/register"><Button size="sm">Register Passkey</Button></Link>
        </Card>
      </div>

      <Card className="p-5">
        <h2 className="text-base font-semibold text-fg">Change Passphrase</h2>
        <form onSubmit={changePw} className="mt-4 grid max-w-xl gap-3 sm:grid-cols-2">
          <div className="sm:col-span-2"><Label htmlFor="cp-cur">Current password</Label><Input id="cp-cur" type="password" value={pw.currentPassword} onChange={(e) => setPw({ ...pw, currentPassword: e.target.value })} /></div>
          <div><Label htmlFor="cp-new">New passphrase (15+ chars)</Label><Input id="cp-new" type="password" value={pw.newPassword} onChange={(e) => setPw({ ...pw, newPassword: e.target.value })} required /></div>
          <div><Label htmlFor="cp-con">Confirm new passphrase</Label><Input id="cp-con" type="password" value={pw.confirmPassword} onChange={(e) => setPw({ ...pw, confirmPassword: e.target.value })} required /></div>
          <div className="sm:col-span-2"><Button type="submit" size="sm">Update Passphrase</Button></div>
        </form>
      </Card>

      <Card className="p-5">
        <h2 className="text-base font-semibold text-fg">Change Sign-In Email</h2>
        <p className="mt-1 text-xs text-fg-muted">Your current email stays active until you confirm the verification link sent to the new address.</p>
        <form onSubmit={async (e) => {
          e.preventDefault(); setErr(''); setMsg('');
          try { const r = await phase3Api.changeEmail(em); setMsg(r.message); setEm({ newEmail: '', currentPassword: '' }); }
          catch (e2: any) { setErr(e2.message); }
        }} className="mt-4 grid max-w-xl gap-3 sm:grid-cols-2">
          <div><Label htmlFor="ce-new">New email address</Label><Input id="ce-new" type="email" value={em.newEmail} onChange={(e) => setEm({ ...em, newEmail: e.target.value })} required /></div>
          <div><Label htmlFor="ce-pw">Current password</Label><Input id="ce-pw" type="password" value={em.currentPassword} onChange={(e) => setEm({ ...em, currentPassword: e.target.value })} required /></div>
          <div className="sm:col-span-2"><Button type="submit" size="sm" variant="secondary">Send Email Change Confirmation</Button></div>
        </form>
      </Card>
    </div>
  );
}

// 26. Active Devices
export function ActiveDevicesPage() {
  const [sessions, setSessions] = useState<any[]>([]);
  const [msg, setMsg] = useState('');
  const load = () => phase3Api.sessions().then(setSessions).catch(() => {});
  useEffect(() => { load(); }, []);
  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div><h1 className="text-2xl font-semibold text-fg">Active Devices &amp; Sessions</h1><p className="text-sm text-fg-secondary">Revoking a device immediately disconnects its active WebSocket stream.</p></div>
        <Button variant="secondary" size="sm" onClick={async () => { await phase3Api.logoutAll(); setMsg('All sessions revoked.'); load(); }}>Sign Out All Devices</Button>
      </div>
      {msg ? <Alert tone="success" title="Done">{msg}</Alert> : null}
      <div className="space-y-2">
        {sessions.map((s) => (
          <Card key={s.id} className="flex flex-wrap items-center justify-between gap-3 p-4">
            <div>
              <p className="text-sm font-semibold text-fg">{s.deviceLabel} {s.isCurrent ? <Badge tone="success">This device</Badge> : null}</p>
              <p className="text-xs text-fg-muted">{s.authMethod} · IP: {s.ipAddress || 'local'} · Org: {s.activeOrgName || 'none'}</p>
            </div>
            <Button variant="secondary" size="sm" onClick={async () => { await phase3Api.revokeSession(s.id); load(); }}>Revoke</Button>
          </Card>
        ))}
        {sessions.length === 0 ? <Card className="p-6 text-sm text-fg-muted">No server-managed session active (dev persona mode or signed out).</Card> : null}
      </div>
    </div>
  );
}

// 27. Login History
export function LoginHistoryPage() {
  const [rows, setRows] = useState<any[]>([]);
  useEffect(() => { phase3Api.loginHistory().then(setRows).catch(() => {}); }, []);
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-semibold text-fg">Login History</h1>
      <Card className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-border bg-surface-secondary text-xs uppercase text-fg-muted">
            <tr><th className="p-3">Event</th><th className="p-3">Outcome</th><th className="p-3">Method</th><th className="p-3">IP</th><th className="p-3">Timestamp</th></tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r.id} className="border-b border-border">
                <td className="p-3 font-medium text-fg">{r.eventType}</td>
                <td className="p-3"><Badge tone={r.outcome === 'success' ? 'success' : 'critical'}>{r.outcome}</Badge></td>
                <td className="p-3 text-fg-secondary">{r.authMethod || '—'}</td>
                <td className="p-3 font-mono text-xs text-fg-muted">{r.ipAddress || '—'}</td>
                <td className="p-3 text-xs text-fg-muted">{new Date(r.createdAt).toLocaleString()}</td>
              </tr>
            ))}
            {rows.length === 0 ? <tr><td colSpan={5} className="p-6 text-center text-fg-muted">No authentication events recorded yet.</td></tr> : null}
          </tbody>
        </table>
      </Card>
    </div>
  );
}

// 28. Connected Accounts
export function ConnectedAccountsPage() {
  const [sec, setSec] = useState<any>(null);
  const load = () => phase3Api.securitySummary().then(setSec).catch(() => {});
  useEffect(() => { load(); }, []);
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-semibold text-fg">Connected Accounts</h1>
      <p className="text-sm text-fg-secondary">Explicit account linking prevents silent email-collision merges. Your final sign-in method cannot be removed.</p>
      <div className="grid gap-3 md:grid-cols-3">
        {(sec?.oauthProviders || []).map((p: any) => {
          const linked = (sec?.connectedAccounts || []).find((c: any) => c.provider === p.provider);
          return (
            <Card key={p.provider} className="p-4 space-y-3">
              <div className="flex items-center justify-between"><span className="font-semibold text-fg">{p.label}</span><Badge tone={linked ? 'success' : p.configured ? 'info' : 'neutral'}>{linked ? 'Linked' : p.configured ? 'Available' : 'Pending Creds'}</Badge></div>
              <p className="text-xs text-fg-muted">{linked ? linked.providerEmail : 'Configure OAuth env vars to enable live sign-in.'}</p>
              {linked ? <Button size="sm" variant="secondary" onClick={async () => { await phase3Api.oauthDisconnect(p.provider); load(); }}>Disconnect</Button> : null}
            </Card>
          );
        })}
      </div>
    </div>
  );
}

// 29 & 30. Employee Directory (with Invite + CSV Bulk Preview + Suspend/Offboard)
export function EmployeeDirectoryAdminPage() {
  const [employees, setEmployees] = useState<any[]>([]);
  const [invites, setInvites] = useState<any[]>([]);
  const [roles, setRoles] = useState<any[]>([]);
  const [q, setQ] = useState('');
  const [invite, setInvite] = useState({ email: '', fullName: '', roleKey: 'developer', accessType: 'employee' });
  const [csv, setCsv] = useState('email,fullName,roleKey\ndev.one@example.com,Dev One,developer\nqa.one@example.com,QA One,qa_engineer');
  const [preview, setPreview] = useState<any>(null);
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const load = () => {
    phase3Api.employees(q).then(setEmployees).catch(() => {});
    phase3Api.invitations().then(setInvites).catch(() => {});
    phase3Api.roles().then(setRoles).catch(() => {});
  };
  useEffect(() => { load(); }, [q]);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div><h1 className="text-2xl font-semibold text-fg">Employee Directory &amp; Invitations</h1><p className="text-sm text-fg-secondary">Manage members, client/guest access expiration, suspension, offboarding, and bulk CSV invites.</p></div>
        <Input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Search employees…" className="max-w-xs" />
      </div>
      {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Action blocked">{err}</Alert> : null}

      <div className="grid gap-4 lg:grid-cols-2">
        <Card className="p-5 space-y-3">
          <h2 className="flex items-center gap-2 font-semibold text-fg"><UserPlus className="h-4 w-4 text-primary" /> Invite Member</h2>
          <div className="grid gap-2 sm:grid-cols-2">
            <Input value={invite.email} onChange={(e) => setInvite({ ...invite, email: e.target.value })} placeholder="email@company.com" />
            <Input value={invite.fullName} onChange={(e) => setInvite({ ...invite, fullName: e.target.value })} placeholder="Full name" />
            <select value={invite.roleKey} onChange={(e) => setInvite({ ...invite, roleKey: e.target.value })} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
              {roles.filter((r) => r.key !== 'owner').map((r) => <option key={r.id} value={r.key}>{r.name}</option>)}
            </select>
            <select value={invite.accessType} onChange={(e) => setInvite({ ...invite, accessType: e.target.value })} className="h-10 rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
              <option value="employee">Employee</option><option value="client">Client (Isolated)</option><option value="guest">Guest (Time-limited)</option>
            </select>
          </div>
          <Button size="sm" onClick={async () => {
            setErr(''); setMsg('');
            try { await phase3Api.createInvitation(invite); setMsg('Invitation queued in Local Mail Capture.'); setInvite({ email: '', fullName: '', roleKey: 'developer', accessType: 'employee' }); load(); }
            catch (e2) { setErr(e2 instanceof ApiHttpError ? e2.message : 'Invite failed'); }
          }}>Send Invitation</Button>
        </Card>

        <Card className="p-5 space-y-3">
          <h2 className="font-semibold text-fg">Bulk CSV Invite Dry-Run Preview</h2>
          <textarea value={csv} onChange={(e) => setCsv(e.target.value)} rows={3} className="w-full rounded-md border border-border-input bg-[var(--bg-input)] p-2 font-mono text-xs text-fg" />
          <div className="flex flex-wrap gap-2">
            <Button size="sm" variant="secondary" onClick={async () => { setPreview(await phase3Api.bulkPreview(csv)); }}>Validate CSV</Button>
            {preview && preview.validCount > 0 ? (
              <Button size="sm" onClick={async () => {
                setErr('');
                try {
                  const res = await phase3Api.bulkCommit(csv);
                  setMsg(`Committed ${res.createdCount} invite(s); skipped ${res.skippedCount}, invalid ${res.invalidCount}.`);
                  setPreview(null);
                  load();
                } catch (e2: any) { setErr(e2.message); }
              }}>Send {preview.validCount} Valid Invite(s)</Button>
            ) : null}
          </div>
          {preview ? <p className="text-xs text-fg-secondary">Valid rows: <strong>{preview.validCount}</strong> · Invalid rows: <strong>{preview.invalidCount}</strong></p> : null}
        </Card>
      </div>

      <Card className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-border bg-surface-secondary text-xs uppercase text-fg-muted">
            <tr><th className="p-3">Employee</th><th className="p-3">Role</th><th className="p-3">Department</th><th className="p-3">MFA</th><th className="p-3">Status</th><th className="p-3">Actions</th></tr>
          </thead>
          <tbody>
            {employees.map((e) => (
              <tr key={e.userId} className="border-b border-border">
                <td className="p-3"><Link to={`/people/employees/${e.userId}`} className="font-medium text-primary hover:underline">{e.fullName}</Link><div className="text-xs text-fg-muted">{e.email || 'Hidden by policy'}</div></td>
                <td className="p-3">
                  <select
                    aria-label={`Change role for ${e.fullName}`}
                    value={e.roleKey}
                    disabled={e.roleKey === 'owner'}
                    onChange={async (ev) => {
                      setErr('');
                      try { await phase3Api.changeMemberRole(e.userId, ev.target.value); setMsg(`Updated role for ${e.fullName}.`); load(); }
                      catch (e2: any) { setErr(e2.message); }
                    }}
                    className="h-8 rounded border border-border-input bg-[var(--bg-input)] px-2 text-xs text-fg"
                  >
                    {roles.map((r) => <option key={r.id} value={r.key}>{r.name}</option>)}
                  </select>
                </td>
                <td className="p-3 text-fg-secondary">{e.department || '—'}</td>
                <td className="p-3"><Badge tone={e.mfaEnabled ? 'success' : 'neutral'}>{e.mfaEnabled ? 'On' : 'Off'}</Badge></td>
                <td className="p-3"><Badge tone={e.status === 'active' ? 'success' : 'warning'}>{e.status}</Badge></td>
                <td className="p-3 flex gap-1.5 flex-wrap">
                  <Link to={`/people/employees/${e.userId}`}><Button size="sm" variant="secondary">Details</Button></Link>
                  {e.roleKey !== 'owner' && e.status === 'active' ? (
                    <>
                      <Button size="sm" variant="secondary" onClick={async () => { try { await phase3Api.memberLifecycle(e.userId, 'suspend', 'Admin pause'); load(); } catch (e2: any) { setErr(e2.message); } }}>Suspend</Button>
                      <Button size="sm" variant="ghost" onClick={async () => { try { await phase3Api.memberLifecycle(e.userId, 'offboard', 'Offboarded'); load(); } catch (e2: any) { setErr(e2.message); } }}>Offboard</Button>
                    </>
                  ) : e.status === 'suspended' ? (
                    <Button size="sm" variant="secondary" onClick={async () => { await phase3Api.memberLifecycle(e.userId, 'reactivate', 'Restored'); load(); }}>Reactivate</Button>
                  ) : null}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </Card>

      {invites.length > 0 ? (
        <Card className="p-4 space-y-2">
          <h3 className="text-sm font-semibold text-fg">Pending &amp; Past Invitations</h3>
          {invites.map((i) => (
            <div key={i.id} className="flex flex-wrap items-center justify-between gap-2 border-b border-border py-2 text-sm last:border-0">
              <span>{i.email} <Badge tone="neutral">{i.roleKey}</Badge> <Badge tone={i.status === 'pending' ? 'info' : 'neutral'}>{i.status}</Badge></span>
              {i.status === 'pending' ? (
                <div className="flex gap-1.5">
                  <Button size="sm" variant="secondary" onClick={async () => { await phase3Api.resendInvitation(i.id); setMsg(`Resent invitation to ${i.email}`); load(); }}>Resend</Button>
                  <Button size="sm" variant="ghost" onClick={async () => { await phase3Api.revokeInvitation(i.id); load(); }}><Trash2 className="h-3.5 w-3.5" /> Revoke</Button>
                </div>
              ) : null}
            </div>
          ))}
        </Card>
      ) : null}
    </div>
  );
}

// 31. Roles & Permissions (21 templates + Custom Role Builder)
export function RolesPermissionsPage() {
  const [roles, setRoles] = useState<any[]>([]);
  const [perms, setPerms] = useState<any[]>([]);
  const [form, setForm] = useState({ key: '', name: '', description: '', permissions: [] as string[] });
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const load = () => {
    phase3Api.roles().then(setRoles).catch(() => {});
    phase3Api.permissions().then(setPerms).catch(() => {});
  };
  useEffect(() => { load(); }, []);
  const togglePerm = (k: string) => setForm((f) => ({ ...f, permissions: f.permissions.includes(k) ? f.permissions.filter((x) => x !== k) : [...f.permissions, k] }));

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div><h1 className="text-2xl font-semibold text-fg">Roles &amp; Permissions (RBAC)</h1><p className="text-sm text-fg-secondary">{roles.length} role(s) &amp; {perms.length} permission(s) loaded live from PostgreSQL with anti-escalation protection.</p></div>
        <div className="flex flex-wrap gap-2">
          <Link to="/admin/field-permissions"><Button size="sm" variant="secondary">Field Permissions</Button></Link>
          <Link to="/admin/project-roles"><Button size="sm" variant="secondary">Project Roles</Button></Link>
        </div>
      </div>
      {msg ? <Alert tone="success" title="Created">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Blocked">{err}</Alert> : null}

      <Card className="p-5 space-y-3">
        <h2 className="font-semibold text-fg">Create Custom Role</h2>
        <div className="grid gap-2 sm:grid-cols-3">
          <Input placeholder="role_key" value={form.key} onChange={(e) => setForm({ ...form, key: e.target.value })} />
          <Input placeholder="Display Name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
          <Input placeholder="Description" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
        </div>
        <div className="flex flex-wrap gap-1.5">
          {perms.map((p) => (
            <button key={p.key} type="button" onClick={() => togglePerm(p.key)} className={`rounded-full border px-2.5 py-1 text-xs ${form.permissions.includes(p.key) ? 'border-primary bg-primary-soft text-primary-soft-fg font-semibold' : 'border-border text-fg-secondary'}`}>
              {p.key}
            </button>
          ))}
        </div>
        <Button size="sm" onClick={async () => {
          setErr(''); setMsg('');
          try { await phase3Api.createCustomRole(form); setMsg('Custom role created.'); setForm({ key: '', name: '', description: '', permissions: [] }); load(); }
          catch (e2: any) { setErr(e2.message); }
        }}>Create Role</Button>
      </Card>

      <RoleMatrixSection roles={roles} permissions={perms} onReload={load} />

      <div className="grid gap-3 md:grid-cols-2 lg:grid-cols-3">
        {roles.map((r) => (
          <Card key={r.id} className="p-4 space-y-2">
            <div className="flex items-center justify-between"><span className="font-semibold text-fg">{r.name}</span><Badge tone={r.isCustom ? 'info' : 'neutral'}>{r.isCustom ? 'Custom' : `Rank ${r.rank}`}</Badge></div>
            <p className="text-xs text-fg-secondary">{r.description}</p>
            <p className="text-xs text-fg-muted">{(r.permissions || []).length} permission(s)</p>
          </Card>
        ))}
      </div>
    </div>
  );
}

// 32. Teams & 33. Departments
export function TeamsPage() {
  const [teams, setTeams] = useState<any[]>([]);
  const [form, setForm] = useState({ key: '', name: '', description: '' });
  const load = () => phase3Api.teams().then(setTeams).catch(() => {});
  useEffect(() => { load(); }, []);
  return (
    <div className="space-y-4">
      <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Users className="h-5 w-5 text-primary" /> Team Management</h1>
      <Card className="flex flex-wrap gap-2 p-4">
        <Input placeholder="KEY (e.g. PLAT)" value={form.key} onChange={(e) => setForm({ ...form, key: e.target.value })} className="w-36" />
        <Input placeholder="Team name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} className="flex-1 min-w-[180px]" />
        <Button size="sm" onClick={async () => { await phase3Api.createTeam(form); setForm({ key: '', name: '', description: '' }); load(); }}>Add Team</Button>
      </Card>
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {teams.map((t) => <Card key={t.id} className="p-4"><p className="font-semibold text-fg">{t.name} <Badge tone="neutral">{t.key}</Badge></p><p className="mt-1 text-xs text-fg-muted">Members: {t.memberCount}</p></Card>)}
      </div>
    </div>
  );
}

export function DepartmentsPage() {
  const [depts, setDepts] = useState<any[]>([]);
  const [form, setForm] = useState({ code: '', name: '', description: '' });
  const load = () => phase3Api.departments().then(setDepts).catch(() => {});
  useEffect(() => { load(); }, []);
  return (
    <div className="space-y-4">
      <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Building2 className="h-5 w-5 text-primary" /> Department Management</h1>
      <Card className="flex flex-wrap gap-2 p-4">
        <Input placeholder="CODE (e.g. ENG)" value={form.code} onChange={(e) => setForm({ ...form, code: e.target.value })} className="w-36" />
        <Input placeholder="Department name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} className="flex-1 min-w-[180px]" />
        <Button size="sm" onClick={async () => { await phase3Api.createDepartment(form); setForm({ code: '', name: '', description: '' }); load(); }}>Add Department</Button>
      </Card>
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {depts.map((d) => <Card key={d.id} className="p-4"><p className="font-semibold text-fg">{d.name} <Badge tone="neutral">{d.code}</Badge></p><p className="mt-1 text-xs text-fg-muted">{d.description || 'Active department'}</p></Card>)}
      </div>
    </div>
  );
}

// 34. Organization Settings
export function OrganizationSettingsPage() {
  const [settings, setSettings] = useState<any>(null);
  const [msg, setMsg] = useState('');
  useEffect(() => { phase3Api.orgSettings().then(setSettings).catch(() => {}); }, []);
  if (!settings) return <Card className="p-6 text-sm text-fg-muted">Loading organization settings…</Card>;
  return (
    <div className="space-y-5 max-w-2xl">
      <div className="flex items-center justify-between"><h1 className="text-2xl font-semibold text-fg">Organization Settings</h1><Link to="/admin/ownership-transfer"><Button size="sm" variant="secondary">Transfer Ownership</Button></Link></div>
      {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
      <Card className="p-5 space-y-4">
        <div><Label htmlFor="os-name">Organization name</Label><Input id="os-name" value={settings.name} onChange={(e) => setSettings({ ...settings, name: e.target.value })} /></div>
        <div><Label htmlFor="os-tz">Default timezone</Label><Input id="os-tz" value={settings.defaultTimezone || ''} onChange={(e) => setSettings({ ...settings, defaultTimezone: e.target.value })} /></div>
        <div>
          <Label htmlFor="os-mfa">MFA enforcement policy</Label>
          <select id="os-mfa" value={settings.securityPolicy?.mfaPolicy || 'optional'} onChange={(e) => setSettings({ ...settings, securityPolicy: { ...settings.securityPolicy, mfaPolicy: e.target.value } })} className="h-10 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
            <option value="optional">Optional for members</option><option value="admins">Required for administrators</option><option value="all">Required for all employees</option>
          </select>
        </div>
        <Button size="sm" onClick={async () => { await phase3Api.updateOrgSettings(settings); setMsg('Settings & security policy saved.'); }}>Save Changes</Button>
      </Card>
    </div>
  );
}

// 35. Ownership Transfer
export function OwnershipTransferPage() {
  const [members, setMembers] = useState<any[]>([]);
  const [toUserId, setToUserId] = useState('');
  const [reason, setReason] = useState('');
  const [token, setToken] = useState('');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  useEffect(() => { phase3Api.employees().then(setMembers).catch(() => {}); }, []);
  return (
    <div className="space-y-5 max-w-xl">
      <h1 className="text-2xl font-semibold text-fg">Company Ownership Transfer</h1>
      <Alert tone="warning" title="Sensitive action">Transferring ownership swaps the target to Owner and demotes the current Owner to Administrator after explicit confirmation.</Alert>
      {msg ? <Alert tone="success" title="Updated">{msg}</Alert> : null}
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
      <Card className="p-5 space-y-3">
        <select value={toUserId} onChange={(e) => setToUserId(e.target.value)} className="h-10 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
          <option value="">Select recipient member…</option>
          {members.filter((m) => m.roleKey !== 'owner' && m.status === 'active').map((m) => <option key={m.userId} value={m.userId}>{m.fullName} ({m.email})</option>)}
        </select>
        <Input placeholder="Reason for transfer" value={reason} onChange={(e) => setReason(e.target.value)} />
        <Button size="sm" disabled={!toUserId} onClick={async () => {
          setErr('');
          try { const r = await phase3Api.initiateTransfer(toUserId, reason); setMsg(`Transfer initiated (status: ${r.status}).`); }
          catch (e2: any) { setErr(e2.message); }
        }}>Initiate Transfer</Button>
      </Card>
      <Card className="p-5 space-y-3">
        <h2 className="font-semibold text-fg">Accept Incoming Transfer</h2>
        <Input placeholder="Transfer token" value={token} onChange={(e) => setToken(e.target.value)} />
        <Button size="sm" variant="secondary" disabled={!token} onClick={async () => {
          setErr('');
          try { await phase3Api.acceptTransfer(token); setMsg('Ownership transfer completed!'); }
          catch (e2: any) { setErr(e2.message); }
        }}>Accept Transfer</Button>
      </Card>
    </div>
  );
}

// Live Append-Only Audit Logs + Dev Mail Capture Viewer
export function AuditLogsPage() {
  const [rows, setRows] = useState<any[]>([]);
  useEffect(() => { phase3Api.auditLogs().then(setRows).catch(() => {}); }, []);
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-semibold text-fg">Immutable Audit Logs</h1>
      <p className="text-sm text-fg-secondary">Protected by PostgreSQL trigger <code>trg_audit_logs_immutable</code> (updates and deletes blocked at database level).</p>
      <Card className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-border bg-surface-secondary text-xs uppercase text-fg-muted"><tr><th className="p-3">Actor</th><th className="p-3">Action</th><th className="p-3">Resource</th><th className="p-3">Outcome</th><th className="p-3">Time</th></tr></thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r.id} className="border-b border-border">
                <td className="p-3 text-fg">{r.actorName}</td>
                <td className="p-3 font-mono text-xs text-fg">{r.action}</td>
                <td className="p-3 text-fg-secondary">{r.resourceType}</td>
                <td className="p-3"><Badge tone={r.outcome === 'allowed' ? 'success' : 'critical'}>{r.outcome}</Badge></td>
                <td className="p-3 text-xs text-fg-muted">{new Date(r.createdAt).toLocaleString()}</td>
              </tr>
            ))}
            {rows.length === 0 ? <tr><td colSpan={5} className="p-6 text-center text-fg-muted">No audit entries yet.</td></tr> : null}
          </tbody>
        </table>
      </Card>
    </div>
  );
}

export function DevMailCapturePage() {
  const [mails, setMails] = useState<any[]>([]);
  const load = () => phase3Api.devMailCapture().then(setMails).catch(() => {});
  useEffect(() => { load(); }, []);
  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between"><h1 className="flex items-center gap-2 text-2xl font-semibold text-fg"><Mail className="h-5 w-5 text-primary" /> Local Dev Mail Capture</h1><Button size="sm" variant="secondary" onClick={load}>Refresh</Button></div>
      <p className="text-sm text-fg-secondary">Development-only mailbox: zero external emails leave this machine. Click captured links directly to test verification, reset, and invite flows.</p>
      <div className="space-y-3">
        {mails.map((m) => (
          <Card key={m.id} className="p-4 space-y-2">
            <div className="flex flex-wrap items-center justify-between gap-2"><span className="font-semibold text-fg">{m.subject}</span><Badge tone="info">{m.templateKey}</Badge></div>
            <p className="text-xs text-fg-muted">To: {m.recipient} · {new Date(m.createdAt).toLocaleString()}</p>
            <pre className="whitespace-pre-wrap rounded bg-surface-secondary p-2.5 text-xs text-fg-secondary">{m.textBody}</pre>
            {m.actionUrl ? <a href={m.actionUrl} className="inline-block text-xs font-medium text-primary underline">{m.actionUrl}</a> : null}
          </Card>
        ))}
        {mails.length === 0 ? <Card className="p-6 text-sm text-fg-muted">No captured emails yet. Register a user or send an invitation to see emails here.</Card> : null}
      </div>
    </div>
  );
}
