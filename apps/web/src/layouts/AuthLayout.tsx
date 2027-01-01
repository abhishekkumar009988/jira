import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { CheckCircle2, Lock, ShieldCheck } from 'lucide-react';

interface AuthLayoutProps {
  title: string;
  subtitle?: string;
  children: ReactNode;
  footer?: ReactNode;
}

export function AuthLayout({ title, subtitle, children, footer }: AuthLayoutProps) {
  return (
    <div className="min-h-screen bg-app text-fg lg:grid lg:grid-cols-12">
      {/* Left enterprise brand panel (desktop) */}
      <aside className="hidden flex-col justify-between bg-[var(--sidebar-bg)] p-10 text-[var(--sidebar-fg)] lg:col-span-5 lg:flex">
        <div>
          <Link to="/welcome" className="inline-flex items-center gap-2.5 text-lg font-bold text-white">
            <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-[var(--color-primary)] text-sm font-bold text-white">
              P
            </span>
            ProjectOS
          </Link>
          <h2 className="mt-10 text-3xl font-semibold leading-tight text-white">
            Enterprise delivery, security, and team governance in one workspace.
          </h2>
          <p className="mt-4 max-w-md text-sm leading-6 text-[var(--sidebar-fg-muted)]">
            Multi-tenant PostgreSQL Row-Level Security, Argon2id passphrase protection, TOTP MFA, WebAuthn passkeys,
            and role-based field permissions built for real engineering teams.
          </p>
        </div>
        <ul className="space-y-3 text-sm text-[var(--sidebar-fg)]">
          <li className="flex items-center gap-2.5"><ShieldCheck className="h-4 w-4 text-[var(--sidebar-fg-muted)]" /> Server-managed HttpOnly sessions &amp; CSRF defense</li>
          <li className="flex items-center gap-2.5"><Lock className="h-4 w-4 text-[var(--sidebar-fg-muted)]" /> DB-backed RBAC role templates + anti-escalation custom roles</li>
          <li className="flex items-center gap-2.5"><CheckCircle2 className="h-4 w-4 text-[var(--sidebar-fg-muted)]" /> Strict tenant isolation &amp; append-only audit logs</li>
        </ul>
      </aside>

      {/* Right form workspace */}
      <main className="flex flex-1 flex-col items-center justify-center px-4 py-10 sm:px-8 lg:col-span-7">
        <div className="mb-6 flex items-center gap-2 lg:hidden">
          <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary text-sm font-bold text-on-primary">P</span>
          <span className="text-lg font-bold text-fg">ProjectOS</span>
        </div>
        <div className="w-full max-w-md rounded-xl border border-border bg-surface p-6 shadow-sm sm:p-8">
          <h1 className="text-2xl font-semibold tracking-tight text-fg">{title}</h1>
          {subtitle ? <p className="mt-1.5 text-sm leading-5 text-fg-secondary">{subtitle}</p> : null}
          <div className="mt-6">{children}</div>
          {footer ? <div className="mt-6 border-t border-border pt-4 text-center text-sm text-fg-secondary">{footer}</div> : null}
        </div>
        <p className="mt-6 text-xs text-fg-muted">
          Protected workspace · <Link to="/" className="underline hover:text-fg">Workspace Overview</Link> · <Link to="/admin/dev-mail" className="underline hover:text-fg">Local Mail Capture</Link>
        </p>
      </main>
    </div>
  );
}
