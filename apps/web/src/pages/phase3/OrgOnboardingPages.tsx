import { useEffect, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { Building2, CheckCircle2, Circle, ShieldAlert } from 'lucide-react';
import { AuthLayout } from '@/layouts/AuthLayout';
import { Alert, Button, Input, Label } from '@/components/ui';
import { apiClient } from '@/configuration/env';
import { ApiHttpError, phase3Api } from '@/services/phase3Api';

// 15. Choose Organization
export function ChooseOrganizationPage() {
  const nav = useNavigate();
  const [orgs, setOrgs] = useState<Array<{ id: string; name: string; slug: string }>>([]);
  const [err, setErr] = useState('');
  useEffect(() => {
    apiClient.listOrganizations().then((r) => setOrgs(r.data)).catch(() => setErr('Sign in first to list your organizations.'));
  }, []);
  const pick = async (id: string) => {
    try {
      await phase3Api.switchOrg(id);
      nav('/');
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Unable to switch organization.');
    }
  };
  return (
    <AuthLayout title="Choose organization" subtitle="Select the active company workspace for this session." footer={<Link to="/organizations/new" className="font-medium text-primary hover:underline">+ Create a new organization</Link>}>
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
      <div className="space-y-2.5">
        {orgs.map((o) => (
          <button key={o.id} type="button" onClick={() => pick(o.id)} className="flex w-full items-center justify-between rounded-lg border border-border bg-surface p-3 text-left hover:border-primary hover:bg-surface-secondary">
            <div className="flex items-center gap-3">
              <Building2 className="h-5 w-5 text-primary" />
              <div>
                <p className="text-sm font-semibold text-fg">{o.name}</p>
                <p className="text-xs text-fg-muted">{o.slug}</p>
              </div>
            </div>
            <span className="text-xs font-medium text-primary">Open →</span>
          </button>
        ))}
        {orgs.length === 0 && !err ? <p className="text-sm text-fg-muted">No organizations yet. Create your first workspace below.</p> : null}
      </div>
    </AuthLayout>
  );
}

// 16. Create Organization
export function CreateOrganizationPage() {
  const nav = useNavigate();
  const [form, setForm] = useState({ name: '', slug: '', industry: '', companySize: '1-10', timezone: 'Asia/Kolkata' });
  const [err, setErr] = useState('');
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr('');
    try {
      await phase3Api.createOrg(form);
      nav('/onboarding');
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Could not create organization.');
    }
  };
  return (
    <AuthLayout title="Create organization" subtitle="Set up an isolated tenant workspace with PostgreSQL RLS enabled automatically.">
      <form onSubmit={submit} className="space-y-4">
        {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
        <div className="space-y-1.5"><Label htmlFor="co-name">Company name</Label><Input id="co-name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="Alpha Technologies" required /></div>
        <div className="space-y-1.5"><Label htmlFor="co-slug">Workspace URL slug (optional)</Label><Input id="co-slug" value={form.slug} onChange={(e) => setForm({ ...form, slug: e.target.value })} placeholder="alpha-technologies" /></div>
        <div className="space-y-1.5"><Label htmlFor="co-ind">Industry</Label><Input id="co-ind" value={form.industry} onChange={(e) => setForm({ ...form, industry: e.target.value })} placeholder="Software / SaaS / InsurTech" /></div>
        <div className="space-y-1.5">
          <Label htmlFor="co-tz">Default timezone</Label>
          <Input id="co-tz" value={form.timezone} onChange={(e) => setForm({ ...form, timezone: e.target.value })} />
        </div>
        <Button type="submit" className="w-full">Create Workspace</Button>
      </form>
    </AuthLayout>
  );
}

// 17. Organization Onboarding (8-step persisted wizard with live DB reality counts)
export function OnboardingPage() {
  const [steps, setSteps] = useState<Record<string, any>>({});
  const [idx, setIdx] = useState(0);
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const load = () => phase3Api.onboardingDetailed().then((res) => {
    setSteps(res);
    const ordered = ['stepProfile', 'stepSecurityPolicy', 'stepDepartments', 'stepTeams', 'stepRolesReviewed', 'stepInviteMembers', 'stepFirstProject', 'stepComplete'];
    const firstIncomplete = ordered.findIndex((f) => !res[f]);
    if (firstIncomplete >= 0) setIdx(firstIncomplete);
  }).catch(() => phase3Api.onboarding().then(setSteps).catch((e) => setErr(e.message)));
  useEffect(() => { load(); }, []);

  const counts = steps.actualCounts || {};
  const items = [
    { key: 'profile', field: 'stepProfile', label: 'Company profile & branding', to: '/settings/organization', optional: false, reality: 'Persisted in organizations table' },
    { key: 'security_policy', field: 'stepSecurityPolicy', label: 'Security & MFA policy', to: '/settings/organization', optional: false, reality: `Current MFA policy: ${counts.mfaPolicy || 'optional'}` },
    { key: 'departments', field: 'stepDepartments', label: 'Create departments', to: '/people/departments', optional: true, reality: `${counts.departments ?? 0} active department(s)` },
    { key: 'teams', field: 'stepTeams', label: 'Create engineering & delivery teams', to: '/people/teams', optional: true, reality: `${counts.teams ?? 0} active team(s)` },
    { key: 'roles', field: 'stepRolesReviewed', label: 'Review RBAC roles & permissions', to: '/admin/roles', optional: false, reality: `${counts.roles ?? 0} role(s) available` },
    { key: 'invite', field: 'stepInviteMembers', label: 'Invite employees, clients, or guests', to: '/employees', optional: true, reality: `${counts.members ?? 0} member(s) · ${counts.invitations ?? 0} invite(s)` },
    { key: 'project', field: 'stepFirstProject', label: 'Create your first project', to: '/projects', optional: false, reality: `${counts.projects ?? 0} project(s)` },
    { key: 'complete', field: 'stepComplete', label: 'Launch workspace', to: '/', optional: false, reality: steps.completedAt ? `Completed ${new Date(steps.completedAt).toLocaleString()}` : 'Not completed yet' },
  ];
  const toggle = async (key: string, next: boolean) => {
    setErr(''); setMsg('');
    try {
      await phase3Api.updateOnboarding(key, next);
      await load();
      setMsg(next ? `Marked "${key}" complete and saved to PostgreSQL.` : `Re-opened step "${key}".`);
    } catch (e2: any) { setErr(e2.message); }
  };
  const completedCount = items.filter((it) => Boolean(steps[it.field])).length;
  const active = items[idx] || items[0]!;

  return (
    <AuthLayout title="Organization onboarding" subtitle={`${completedCount}/${items.length} steps completed — progress persists across reloads.`} footer={<Link to="/" className="font-medium text-primary hover:underline">Go to Workspace Overview →</Link>}>
      <div className="space-y-3">
        {msg ? <Alert tone="success" title="Saved">{msg}</Alert> : null}
        {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
        <div className="h-2 w-full overflow-hidden rounded-full bg-surface-secondary">
          <div className="h-full bg-primary transition-all" style={{ width: `${Math.round((completedCount / items.length) * 100)}%` }} />
        </div>
        <div className="rounded-md border border-primary/40 bg-surface-secondary p-3 space-y-2">
          <p className="text-xs font-semibold uppercase text-fg-muted">Step {idx + 1} of {items.length}{active.optional ? ' (Optional)' : ' (Required)'}</p>
          <p className="text-sm font-semibold text-fg">{active.label}</p>
          <p className="text-xs text-fg-secondary">{active.reality}</p>
          <div className="flex flex-wrap gap-2 pt-1">
            <Button size="sm" onClick={() => toggle(active.key, !steps[active.field])}>{steps[active.field] ? 'Mark Incomplete' : 'Mark Complete'}</Button>
            <Link to={active.to}><Button size="sm" variant="secondary">Open Screen</Button></Link>
            {active.optional && !steps[active.field] ? <Button size="sm" variant="ghost" onClick={() => setIdx((i) => Math.min(items.length - 1, i + 1))}>Skip Optional</Button> : null}
          </div>
          <div className="flex justify-between pt-2">
            <Button size="sm" variant="ghost" disabled={idx <= 0} onClick={() => setIdx((i) => Math.max(0, i - 1))}>← Previous</Button>
            <Button size="sm" variant="ghost" disabled={idx >= items.length - 1} onClick={() => setIdx((i) => Math.min(items.length - 1, i + 1))}>Next →</Button>
          </div>
        </div>
        <div className="space-y-1.5">
          {items.map((it, i) => {
            const done = Boolean(steps[it.field]);
            return (
              <div key={it.key} className={`flex items-center justify-between gap-2 rounded-md border p-2.5 ${i === idx ? 'border-primary bg-surface-secondary' : 'border-border'}`}>
                <button type="button" onClick={() => setIdx(i)} className="flex items-center gap-2 text-left text-xs text-fg">
                  {done ? <CheckCircle2 className="h-4 w-4 text-success" /> : <Circle className="h-4 w-4 text-fg-muted" />}
                  <span className={done ? 'line-through text-fg-muted' : ''}>{it.label}</span>
                </button>
                <Link to={it.to} className="text-xs font-medium text-primary hover:underline">Open</Link>
              </div>
            );
          })}
        </div>
      </div>
    </AuthLayout>
  );
}

// 18. Join Organization
export function JoinOrganizationPage() {
  const nav = useNavigate();
  const [token, setToken] = useState('');
  return (
    <AuthLayout title="Join an organization" subtitle="Paste the invitation token sent by your administrator.">
      <form onSubmit={(e) => { e.preventDefault(); nav(`/invitations/accept?token=${encodeURIComponent(token)}`); }} className="space-y-4">
        <div className="space-y-1.5"><Label htmlFor="jo-tok">Invitation token</Label><Input id="jo-tok" value={token} onChange={(e) => setToken(e.target.value)} required /></div>
        <Button type="submit" className="w-full">Review Invitation</Button>
      </form>
    </AuthLayout>
  );
}

// 19. Accept Invitation
export function AcceptInvitationPage() {
  const [params] = useSearchParams();
  const nav = useNavigate();
  const token = params.get('token') || '';
  const [err, setErr] = useState('');
  const accept = async () => {
    setErr('');
    try {
      await phase3Api.acceptInvitation(token);
      nav('/');
    } catch (e2) {
      if (e2 instanceof ApiHttpError && e2.code === 'INVITATION_EXPIRED') {
        nav('/invitations/expired');
        return;
      }
      if (e2 instanceof ApiHttpError && e2.code === 'INVITATION_REVOKED') {
        nav('/invitations/revoked');
        return;
      }
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Unable to accept invitation.');
    }
  };
  return (
    <AuthLayout title="Accept invitation" subtitle="Confirm to join this organization using your signed-in account.">
      {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
      <Button className="mt-3 w-full" disabled={!token} onClick={accept}>Accept &amp; Join Workspace</Button>
    </AuthLayout>
  );
}

// 20–24. Status Pages
export function InvitationExpiredPage() {
  return <AuthLayout title="Invitation expired" subtitle="This invitation link has passed its expiry window. Ask your organization admin for a fresh invite."><Link to="/login" className="block"><Button className="w-full">Back to Sign In</Button></Link></AuthLayout>;
}
export function InvitationRevokedPage() {
  return <AuthLayout title="Invitation revoked" subtitle="An administrator cancelled this invitation before it was accepted."><Link to="/login" className="block"><Button className="w-full">Back to Sign In</Button></Link></AuthLayout>;
}
export function AccessDeniedPage() {
  return <AuthLayout title="Access denied" subtitle="Your current role does not hold permission for this resource."><div className="mb-4 flex items-center gap-2 rounded-md border border-border p-3 text-sm text-fg-secondary"><ShieldAlert className="h-4 w-4 text-critical" /> This attempt may be recorded in the organization audit log.</div><Link to="/" className="block"><Button className="w-full">Return to Overview</Button></Link></AuthLayout>;
}
export function AccountSuspendedPage() {
  return <AuthLayout title="Account suspended" subtitle="Your access has been paused and active sessions were revoked. Contact your organization administrator to restore access."><Link to="/welcome" className="block"><Button variant="secondary" className="w-full">Back to Home</Button></Link></AuthLayout>;
}
export function SessionExpiredPage() {
  return <AuthLayout title="Session expired" subtitle="For your security, your session ended after inactivity or password change."><Link to="/login" className="block"><Button className="w-full">Sign In Again</Button></Link></AuthLayout>;
}
