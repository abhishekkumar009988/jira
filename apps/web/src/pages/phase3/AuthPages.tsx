import { useEffect, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { Eye, EyeOff, KeyRound, MailCheck, ShieldAlert, ShieldCheck } from 'lucide-react';
import { QRCodeSVG } from 'qrcode.react';
import { AuthLayout } from '@/layouts/AuthLayout';
import { Alert, Badge, Button, Input, Label } from '@/components/ui';
import { ApiHttpError, phase3Api } from '@/services/phase3Api';

function PasswordField({ id, label, value, onChange, autoComplete = 'current-password', placeholder = '' }: {
  id: string; label: string; value: string; onChange: (v: string) => void; autoComplete?: string; placeholder?: string;
}) {
  const [show, setShow] = useState(false);
  return (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{label}</Label>
      <div className="relative">
        <Input
          id={id}
          type={show ? 'text' : 'password'}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          autoComplete={autoComplete}
          placeholder={placeholder}
          className="pr-10"
          required
        />
        <button
          type="button"
          onClick={() => setShow((s) => !s)}
          aria-label={show ? 'Hide password' : 'Show password'}
          className="absolute right-2.5 top-1/2 -translate-y-1/2 rounded p-1 text-fg-muted hover:text-fg"
        >
          {show ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
        </button>
      </div>
    </div>
  );
}

// 01. Welcome
export function WelcomePage() {
  return (
    <AuthLayout
      title="Welcome to ProjectOS"
      subtitle="Sign in to your organization workspace or create a new company account."
      footer={<Link to="/login" className="font-medium text-primary hover:underline">Already verified? Sign in</Link>}
    >
      <div className="space-y-3">
        <Link to="/register" className="block"><Button className="w-full">Create Free Account</Button></Link>
        <Link to="/login" className="block"><Button variant="secondary" className="w-full">Sign In with Email</Button></Link>
        <Link to="/organizations/join" className="block"><Button variant="ghost" className="w-full">Join with Invitation Token</Button></Link>
      </div>
      <div className="mt-5 rounded-md border border-border bg-surface-secondary p-3 text-xs text-fg-secondary">
        Languages supported across workspace: <strong>English</strong> · <strong>हिन्दी</strong> · <strong>ਪੰਜਾਬੀ</strong> · <strong>Hinglish</strong>
      </div>
    </AuthLayout>
  );
}

// 02. Login
export function LoginPage() {
  const nav = useNavigate();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [rememberMe, setRememberMe] = useState(false);
  const [err, setErr] = useState('');
  const [loading, setLoading] = useState(false);
  const [providers, setProviders] = useState<Array<{ provider: string; label: string; configured: boolean }>>([]);

  useEffect(() => {
    phase3Api.providers().then(setProviders).catch(() => setProviders([]));
  }, []);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr('');
    setLoading(true);
    try {
      const res = await phase3Api.login({ email, password, rememberMe });
      if (res.mfaRequired) {
        sessionStorage.setItem('projectos-mfa-challenge', res.mfaChallenge);
        nav('/mfa/verify');
        return;
      }
      if (!res.activeOrgId) {
        nav('/organizations/choose');
      } else {
        nav('/');
      }
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Unable to sign in.');
    } finally {
      setLoading(false);
    }
  };

  const startOAuth = async (provider: string) => {
    setErr('');
    try {
      const { authorizationUrl } = await phase3Api.oauthStart(provider, '/');
      window.location.href = authorizationUrl;
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Provider is not configured yet.');
    }
  };

  return (
    <AuthLayout
      title="Sign in to ProjectOS"
      subtitle="Use your verified email passphrase or configured identity provider."
      footer={<>New to ProjectOS? <Link to="/register" className="font-medium text-primary hover:underline">Create an account</Link></>}
    >
      <form onSubmit={submit} className="space-y-4">
        {err ? <Alert tone="critical" title="Sign-in failed">{err}</Alert> : null}
        <div className="space-y-1.5">
          <Label htmlFor="login-email">Email address</Label>
          <Input id="login-email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="email" required />
        </div>
        <PasswordField id="login-pw" label="Password" value={password} onChange={setPassword} />
        <div className="flex items-center justify-between text-xs">
          <label className="flex items-center gap-2 text-fg-secondary">
            <input type="checkbox" checked={rememberMe} onChange={(e) => setRememberMe(e.target.checked)} className="rounded border-border" />
            Remember this device (14 days)
          </label>
          <Link to="/forgot-password" className="font-medium text-primary hover:underline">Forgot password?</Link>
        </div>
        <Button type="submit" className="w-full" disabled={loading}>{loading ? 'Signing in…' : 'Sign In'}</Button>
      </form>

      <div className="my-5 flex items-center gap-3 text-xs text-fg-muted">
        <span className="h-px flex-1 bg-border" /> OR <span className="h-px flex-1 bg-border" />
      </div>

      <div className="space-y-2">
        {providers.map((p) => (
          <Button
            key={p.provider}
            variant="secondary"
            className="w-full justify-between"
            disabled={!p.configured}
            onClick={() => startOAuth(p.provider)}
          >
            <span>Continue with {p.label}</span>
            <Badge tone={p.configured ? 'success' : 'neutral'}>{p.configured ? 'Ready' : 'Pending Creds'}</Badge>
          </Button>
        ))}
        <Link to="/passkeys/register" className="block">
          <Button variant="ghost" className="w-full"><KeyRound className="h-4 w-4" /> Manage / Sign in with Passkey</Button>
        </Link>
      </div>
    </AuthLayout>
  );
}

// 03. Register
export function RegisterPage() {
  const nav = useNavigate();
  const [form, setForm] = useState({
    fullName: '', email: '', password: '', confirmPassword: '',
    termsAccepted: false, preferredLanguage: 'en', timezone: Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC',
  });
  const [err, setErr] = useState('');
  const [loading, setLoading] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr('');
    setLoading(true);
    try {
      await phase3Api.register(form);
      nav(`/verify-email?email=${encodeURIComponent(form.email)}`);
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Registration failed.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <AuthLayout
      title="Create your account"
      subtitle="Use a passphrase of 15 or more characters (supports paste & password managers)."
      footer={<>Already have an account? <Link to="/login" className="font-medium text-primary hover:underline">Sign in</Link></>}
    >
      <form onSubmit={submit} className="space-y-4">
        {err ? <Alert tone="critical" title="Registration error">{err}</Alert> : null}
        <div className="space-y-1.5">
          <Label htmlFor="reg-name">Full name</Label>
          <Input id="reg-name" value={form.fullName} onChange={(e) => setForm({ ...form, fullName: e.target.value })} autoComplete="name" required />
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="reg-email">Work email</Label>
          <Input id="reg-email" type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} autoComplete="email" required />
        </div>
        <PasswordField id="reg-pw" label="Passphrase (min 15 chars)" value={form.password} onChange={(v) => setForm({ ...form, password: v })} autoComplete="new-password" />
        <PasswordField id="reg-cpw" label="Confirm passphrase" value={form.confirmPassword} onChange={(v) => setForm({ ...form, confirmPassword: v })} autoComplete="new-password" />
        <div className="space-y-1.5">
          <Label htmlFor="reg-lang">Preferred language</Label>
          <select id="reg-lang" value={form.preferredLanguage} onChange={(e) => setForm({ ...form, preferredLanguage: e.target.value })} className="h-10 w-full rounded-md border border-border-input bg-[var(--bg-input)] px-3 text-sm text-fg">
            <option value="en">English</option>
            <option value="hi">हिन्दी (Hindi)</option>
            <option value="pa">ਪੰਜਾਬੀ (Punjabi)</option>
            <option value="hinglish">Hinglish</option>
          </select>
        </div>
        <label className="flex items-start gap-2 text-xs text-fg-secondary">
          <input type="checkbox" checked={form.termsAccepted} onChange={(e) => setForm({ ...form, termsAccepted: e.target.checked })} className="mt-0.5 rounded border-border" required />
          <span>I agree to the Terms of Service and Privacy Policy (no data leaves local dev capture).</span>
        </label>
        <Button type="submit" className="w-full" disabled={loading}>{loading ? 'Creating account…' : 'Create Account'}</Button>
      </form>
    </AuthLayout>
  );
}

// 04. Verify Email (POST confirm only — GET never consumes token!)
export function VerifyEmailPage() {
  const [params] = useSearchParams();
  const token = params.get('token') || '';
  const [email, setEmail] = useState(params.get('email') || '');
  const [code, setCode] = useState('');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const [done, setDone] = useState(false);

  const confirm = async (e?: React.FormEvent) => {
    e?.preventDefault();
    setErr('');
    setMsg('');
    try {
      const res = await phase3Api.verifyEmail(token ? { token } : { email, code });
      setMsg(res.message || 'Email verified successfully.');
      setDone(true);
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Verification failed.');
    }
  };

  return (
    <AuthLayout
      title="Verify your email"
      subtitle="Explicit confirmation protects your verification token from email preview scanners."
      footer={<Link to="/resend-verification" className="text-primary hover:underline">Need a new verification link?</Link>}
    >
      {msg ? <Alert tone="success" title="Verified"><div className="flex items-center gap-2"><MailCheck className="h-4 w-4" />{msg}</div></Alert> : null}
      {err ? <Alert tone="critical" title="Verification error">{err}</Alert> : null}

      {done ? (
        <div className="mt-4 space-y-2">
          <Link to="/login" className="block"><Button className="w-full">Continue to Sign In</Button></Link>
        </div>
      ) : token ? (
        <div className="mt-4 space-y-3">
          <p className="text-sm text-fg-secondary">Click below to complete verification for your email address.</p>
          <Button className="w-full" onClick={() => confirm()}>Confirm Email Address</Button>
        </div>
      ) : (
        <form onSubmit={confirm} className="mt-4 space-y-4">
          <div className="space-y-1.5">
            <Label htmlFor="ve-email">Email address</Label>
            <Input id="ve-email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="ve-code">6-digit verification code</Label>
            <Input id="ve-code" value={code} onChange={(e) => setCode(e.target.value)} maxLength={6} placeholder="123456" className="font-mono tracking-widest" required />
          </div>
          <Button type="submit" className="w-full">Verify Code</Button>
          <p className="text-xs text-fg-muted">Tip: In local development, inspect captured links/codes at <Link to="/admin/dev-mail" className="underline">Local Mail Capture</Link>.</p>
        </form>
      )}
    </AuthLayout>
  );
}

// 05. Resend Verification
export function ResendVerificationPage() {
  const [email, setEmail] = useState('');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr('');
    try {
      const res = await phase3Api.resendVerification(email);
      setMsg(res.message);
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Unable to resend.');
    }
  };
  return (
    <AuthLayout title="Resend verification" subtitle="60-second cooldown applies between resend requests." footer={<Link to="/login" className="text-primary hover:underline">Back to Sign In</Link>}>
      <form onSubmit={submit} className="space-y-4">
        {msg ? <Alert tone="success" title="Sent">{msg}</Alert> : null}
        {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
        <div className="space-y-1.5"><Label htmlFor="rv-email">Email address</Label><Input id="rv-email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required /></div>
        <Button type="submit" className="w-full">Send New Verification Email</Button>
      </form>
    </AuthLayout>
  );
}

// 06. Forgot Password
export function ForgotPasswordPage() {
  const [email, setEmail] = useState('');
  const [msg, setMsg] = useState('');
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    const res = await phase3Api.forgotPassword(email);
    setMsg(res.message);
  };
  return (
    <AuthLayout title="Forgot password" subtitle="Reset links expire after 30 minutes and are single-use." footer={<Link to="/login" className="text-primary hover:underline">Back to Sign In</Link>}>
      <form onSubmit={submit} className="space-y-4">
        {msg ? <Alert tone="success" title="Check your email">{msg}</Alert> : null}
        <div className="space-y-1.5"><Label htmlFor="fp-email">Account email</Label><Input id="fp-email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required /></div>
        <Button type="submit" className="w-full">Send Reset Link</Button>
      </form>
    </AuthLayout>
  );
}

// 07. Reset Password
export function ResetPasswordPage() {
  const [params] = useSearchParams();
  const nav = useNavigate();
  const [token, setToken] = useState(params.get('token') || '');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [err, setErr] = useState('');
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr('');
    try {
      await phase3Api.resetPassword({ token, password, confirmPassword });
      nav('/password-reset-success');
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Reset failed.');
    }
  };
  return (
    <AuthLayout title="Reset your password" subtitle="Existing sessions will be revoked; enrolled MFA stays protected.">
      <form onSubmit={submit} className="space-y-4">
        {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
        {!params.get('token') ? <div className="space-y-1.5"><Label htmlFor="rp-tok">Reset token</Label><Input id="rp-tok" value={token} onChange={(e) => setToken(e.target.value)} required /></div> : null}
        <PasswordField id="rp-pw" label="New passphrase (min 15 chars)" value={password} onChange={setPassword} autoComplete="new-password" />
        <PasswordField id="rp-cpw" label="Confirm new passphrase" value={confirmPassword} onChange={setConfirmPassword} autoComplete="new-password" />
        <Button type="submit" className="w-full">Update Password</Button>
      </form>
    </AuthLayout>
  );
}

// 08. Password Reset Successful
export function PasswordResetSuccessPage() {
  return (
    <AuthLayout title="Password updated" subtitle="Your password has been replaced with a new Argon2id hash and old sessions were revoked.">
      <Link to="/login" className="block"><Button className="w-full">Sign In with New Password</Button></Link>
    </AuthLayout>
  );
}

// 09. OAuth Callback
export function OAuthCallbackPage() {
  const [params] = useSearchParams();
  const nav = useNavigate();
  const [err, setErr] = useState('');
  useEffect(() => {
    const prov = params.get('provider') || '';
    const state = params.get('state') || '';
    const code = params.get('code') || '';
    if (!prov || !state || !code) {
      setErr('Missing OAuth callback parameters.');
      return;
    }
    phase3Api.oauthCallback(prov, state, code)
      .then((res) => nav(res.redirectTo || '/'))
      .catch((e2) => setErr(e2 instanceof ApiHttpError ? e2.message : 'OAuth sign-in failed.'));
  }, [params, nav]);

  return (
    <AuthLayout title="Completing sign-in…" subtitle="Verifying provider state, PKCE proof, and identity subject ID.">
      {err ? (
        <div className="space-y-3">
          <Alert tone="critical" title="OAuth error">{err}</Alert>
          <Link to="/login" className="block"><Button className="w-full">Back to Login</Button></Link>
        </div>
      ) : (
        <p className="text-sm text-fg-secondary">Exchanging authorization code securely with the server…</p>
      )}
    </AuthLayout>
  );
}

// 10. MFA Verification
export function MFAVerifyPage() {
  const nav = useNavigate();
  const [code, setCode] = useState('');
  const [err, setErr] = useState('');
  const challenge = sessionStorage.getItem('projectos-mfa-challenge') || '';
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr('');
    try {
      await phase3Api.verifyMfa({ challenge, code, isRecovery: false });
      sessionStorage.removeItem('projectos-mfa-challenge');
      nav('/');
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Invalid authenticator code.');
    }
  };
  return (
    <AuthLayout title="Two-factor verification" subtitle="Enter the 6-digit code from your authenticator app." footer={<Link to="/mfa/recovery" className="text-primary hover:underline">Use a recovery code instead</Link>}>
      <form onSubmit={submit} className="space-y-4">
        {err ? <Alert tone="critical" title="Verification failed">{err}</Alert> : null}
        <div className="space-y-1.5"><Label htmlFor="mfa-code">Authenticator code</Label><Input id="mfa-code" value={code} onChange={(e) => setCode(e.target.value)} maxLength={6} placeholder="123456" className="font-mono text-lg tracking-widest" required /></div>
        <Button type="submit" className="w-full">Verify &amp; Continue</Button>
      </form>
    </AuthLayout>
  );
}

// 11. MFA Enrollment
export function MFAEnrollPage() {
  const [data, setData] = useState<{ factorId: string; otpauthUrl: string; manualKey: string } | null>(null);
  const [code, setCode] = useState('');
  const [recoveryCodes, setRecoveryCodes] = useState<string[]>([]);
  const [err, setErr] = useState('');

  const begin = async () => {
    setErr('');
    try {
      setData(await phase3Api.mfaBegin());
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Fresh login required before enrolling MFA.');
    }
  };

  const confirm = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!data) return;
    setErr('');
    try {
      const res = await phase3Api.mfaConfirm(data.factorId, code);
      setRecoveryCodes(res.recoveryCodes);
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Invalid code.');
    }
  };

  return (
    <AuthLayout title="Enroll Authenticator MFA" subtitle="Scan the QR code with Google Authenticator, Authy, 1Password, or Microsoft Authenticator." footer={<Link to="/settings/security" className="text-primary hover:underline">Back to Security Settings</Link>}>
      {err ? <Alert tone="critical" title="MFA setup error">{err}</Alert> : null}
      {recoveryCodes.length > 0 ? (
        <div className="space-y-4">
          <Alert tone="success" title="MFA Enabled"><div className="flex items-center gap-2"><ShieldCheck className="h-4 w-4" />Save these 10 one-time recovery codes now. They will not be shown again.</div></Alert>
          <div className="grid grid-cols-2 gap-2 rounded-md border border-border bg-surface-secondary p-3 font-mono text-xs">
            {recoveryCodes.map((c) => <div key={c}>{c}</div>)}
          </div>
          <Link to="/settings/security" className="block"><Button className="w-full">Done</Button></Link>
        </div>
      ) : data ? (
        <form onSubmit={confirm} className="space-y-4">
          <div className="flex justify-center rounded-lg border border-border bg-white p-4">
            <QRCodeSVG value={data.otpauthUrl} size={180} />
          </div>
          <div className="rounded-md bg-surface-secondary p-2.5 text-center font-mono text-xs break-all text-fg">{data.manualKey}</div>
          <div className="space-y-1.5"><Label htmlFor="mfa-en-code">6-digit code from app</Label><Input id="mfa-en-code" value={code} onChange={(e) => setCode(e.target.value)} maxLength={6} className="font-mono tracking-widest" required /></div>
          <Button type="submit" className="w-full">Activate MFA</Button>
        </form>
      ) : (
        <Button className="w-full" onClick={begin}>Generate Authenticator Secret</Button>
      )}
    </AuthLayout>
  );
}

// 12. Recovery Code Verification
export function RecoveryCodePage() {
  const nav = useNavigate();
  const [code, setCode] = useState('');
  const [err, setErr] = useState('');
  const challenge = sessionStorage.getItem('projectos-mfa-challenge') || '';
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr('');
    try {
      await phase3Api.verifyMfa({ challenge, code, isRecovery: true });
      sessionStorage.removeItem('projectos-mfa-challenge');
      nav('/');
    } catch (e2) {
      setErr(e2 instanceof ApiHttpError ? e2.message : 'Invalid recovery code.');
    }
  };
  return (
    <AuthLayout title="Recovery code sign-in" subtitle="Each backup code can only be used once." footer={<Link to="/mfa/verify" className="text-primary hover:underline">Back to authenticator code</Link>}>
      <form onSubmit={submit} className="space-y-4">
        {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
        <div className="space-y-1.5"><Label htmlFor="rc-code">Recovery code (XXXX-XXXX-XXXX)</Label><Input id="rc-code" value={code} onChange={(e) => setCode(e.target.value)} placeholder="ABCD-EFGH-JKLM" className="font-mono" required /></div>
        <Button type="submit" className="w-full">Verify Recovery Code</Button>
      </form>
    </AuthLayout>
  );
}

// WebAuthn base64url helpers for real browser / virtual authenticator ceremonies
function b64uToBuf(s: string): ArrayBuffer {
  const pad = '='.repeat((4 - (s.length % 4)) % 4);
  const bin = atob((s + pad).replace(/-/g, '+').replace(/_/g, '/'));
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
  return bytes.buffer;
}
function bufToB64u(buf: ArrayBuffer | null): string {
  if (!buf) return '';
  const bytes = new Uint8Array(buf);
  let bin = '';
  for (const b of bytes) bin += String.fromCharCode(b);
  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

// 13. Passkey Registration (real WebAuthn navigator.credentials.create)
export function PasskeyRegisterPage() {
  const [name, setName] = useState('Primary Passkey');
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const [loginEmail, setLoginEmail] = useState('');
  const nav = useNavigate();

  const register = async () => {
    setErr(''); setMsg('');
    try {
      const { challengeId, options } = await phase3Api.passkeyBegin();
      if (!window.PublicKeyCredential) {
        setErr('WebAuthn is not supported in this browser.');
        return;
      }
      const pk = options.publicKey;
      pk.challenge = b64uToBuf(pk.challenge);
      pk.user.id = b64uToBuf(pk.user.id);
      if (pk.excludeCredentials) {
        pk.excludeCredentials = pk.excludeCredentials.map((c: any) => ({ ...c, id: b64uToBuf(c.id) }));
      }
      const cred = (await navigator.credentials.create({ publicKey: pk })) as PublicKeyCredential | null;
      if (!cred) {
        setErr('Passkey creation cancelled.');
        return;
      }
      const resp = cred.response as AuthenticatorAttestationResponse;
      await phase3Api.passkeyFinish(challengeId, name, {
        id: cred.id,
        rawId: bufToB64u(cred.rawId),
        type: cred.type,
        response: {
          attestationObject: bufToB64u(resp.attestationObject),
          clientDataJSON: bufToB64u(resp.clientDataJSON),
        },
      });
      setMsg(`Passkey "${name}" registered and verified by server.`);
    } catch (e2) {
      setErr(e2 instanceof Error ? e2.message : 'Passkey registration failed.');
    }
  };

  const signInWithPasskey = async () => {
    setErr(''); setMsg('');
    try {
      const { challengeId, options } = await phase3Api.passkeyLoginBegin(loginEmail);
      const pk = options.publicKey;
      pk.challenge = b64uToBuf(pk.challenge);
      if (pk.allowCredentials) {
        pk.allowCredentials = pk.allowCredentials.map((c: any) => ({ ...c, id: b64uToBuf(c.id) }));
      }
      const assertion = (await navigator.credentials.get({ publicKey: pk })) as PublicKeyCredential | null;
      if (!assertion) { setErr('Passkey sign-in cancelled.'); return; }
      const resp = assertion.response as AuthenticatorAssertionResponse;
      const res = await phase3Api.passkeyLoginFinish(challengeId, {
        id: assertion.id,
        rawId: bufToB64u(assertion.rawId),
        type: assertion.type,
        response: {
          authenticatorData: bufToB64u(resp.authenticatorData),
          clientDataJSON: bufToB64u(resp.clientDataJSON),
          signature: bufToB64u(resp.signature),
          userHandle: bufToB64u(resp.userHandle),
        },
      });
      nav(res.activeOrgId ? '/' : '/organizations/choose');
    } catch (e2) {
      setErr(e2 instanceof Error ? e2.message : 'Passkey sign-in failed.');
    }
  };

  return (
    <AuthLayout title="Passkeys (WebAuthn)" subtitle="Phishing-resistant sign-in with Touch ID, Windows Hello, security keys, or virtual authenticator." footer={<Link to="/settings/security" className="text-primary hover:underline">Back to Security Settings</Link>}>
      <div className="space-y-4">
        {msg ? <Alert tone="success" title="Passkey Registered">{msg}</Alert> : null}
        {err ? <Alert tone="critical" title="Error">{err}</Alert> : null}
        <div className="space-y-2 border-b border-border pb-4">
          <Label htmlFor="pk-name">Passkey friendly name</Label>
          <Input id="pk-name" value={name} onChange={(e) => setName(e.target.value)} />
          <Button className="w-full" onClick={register}><KeyRound className="h-4 w-4" /> Register New Passkey</Button>
        </div>
        <div className="space-y-2">
          <Label htmlFor="pk-email">Or sign in with registered passkey</Label>
          <Input id="pk-email" type="email" placeholder="you@company.com" value={loginEmail} onChange={(e) => setLoginEmail(e.target.value)} />
          <Button variant="secondary" className="w-full" disabled={!loginEmail} onClick={signInWithPasskey}>Sign In with Passkey</Button>
        </div>
      </div>
    </AuthLayout>
  );
}

// 14. Account Recovery
export function AccountRecoveryPage() {
  return (
    <AuthLayout title="Account recovery" subtitle="Lost access to your primary sign-in method or MFA device?">
      <div className="space-y-3 text-sm text-fg-secondary">
        <div className="flex items-start gap-2 rounded-md border border-border p-3"><ShieldAlert className="mt-0.5 h-4 w-4 shrink-0 text-warning" /><span>Try a saved one-time recovery code or reset your passphrase first.</span></div>
        <Link to="/forgot-password" className="block"><Button className="w-full">Reset Passphrase</Button></Link>
        <Link to="/mfa/recovery" className="block"><Button variant="secondary" className="w-full">Use MFA Recovery Code</Button></Link>
        <Link to="/resend-verification" className="block"><Button variant="ghost" className="w-full">Resend Verification Email</Button></Link>
      </div>
    </AuthLayout>
  );
}
