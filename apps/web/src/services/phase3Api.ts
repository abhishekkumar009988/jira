// Typed Phase 3 Auth, Organization, RBAC, Employee & Audit API client.
// Uses credentials: 'include' for HttpOnly session cookies and mirrors projectos_csrf into X-CSRF-Token on mutations.

const BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1';

function readCookie(name: string): string {
  const m = document.cookie.match(new RegExp('(?:^|; )' + name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '=([^;]*)'));
  return m && m[1] ? decodeURIComponent(m[1]) : '';
}

export class ApiHttpError extends Error {
  status: number;
  code?: string;
  fields?: Record<string, string>;
  retryAfterSeconds?: number;
  constructor(status: number, message: string, code?: string, fields?: Record<string, string>, retryAfterSeconds?: number) {
    super(message);
    this.status = status;
    this.code = code;
    this.fields = fields;
    this.retryAfterSeconds = retryAfterSeconds;
  }
}

export async function p3Fetch<T = any>(path: string, opts: RequestInit = {}, _retried429 = false): Promise<T> {
  const method = (opts.method || 'GET').toUpperCase();
  const headers: Record<string, string> = {
    Accept: 'application/json',
    ...((opts.headers as Record<string, string>) || {}),
  };
  if (opts.body && !headers['Content-Type']) {
    headers['Content-Type'] = 'application/json';
  }
  if (['POST', 'PUT', 'PATCH', 'DELETE'].includes(method)) {
    const csrf = readCookie('projectos_csrf');
    if (csrf) headers['X-CSRF-Token'] = csrf;
  }
  const devUid = (() => {
    try {
      return sessionStorage.getItem('projectos-dev-user-id') || '';
    } catch {
      return '';
    }
  })();
  if (devUid && !readCookie('projectos_csrf')) {
    headers['X-Dev-User-Id'] = devUid;
  }

  const res = await fetch(`${BASE}${path}`, {
    ...opts,
    method,
    headers,
    credentials: 'include',
  });
  if (res.status === 429 && method === 'GET' && !_retried429) {
    const rawRetry = parseInt(res.headers.get('Retry-After') || '1', 10);
    const delaySec = Number.isFinite(rawRetry) ? Math.min(Math.max(rawRetry, 1), 2) : 1;
    await new Promise((resolve) => setTimeout(resolve, delaySec * 1000));
    return p3Fetch<T>(path, opts, true);
  }
  const text = await res.text();
  const parsed = text ? JSON.parse(text) : {};
  if (!res.ok) {
    const err = parsed?.error || {};
    const ra = res.headers.get('Retry-After');
    const retryAfterSeconds = ra ? parseInt(ra, 10) : undefined;
    const msg = res.status === 429
      ? err.message || `Too many requests. Please wait ${retryAfterSeconds || 5} second(s) and try again.`
      : err.message || `Request failed (${res.status})`;
    throw new ApiHttpError(res.status, msg, err.code, err.fields, retryAfterSeconds);
  }
  return (parsed?.data ?? parsed) as T;
}

export const phase3Api = {
  // Public Auth
  providers: () => p3Fetch<Array<{ provider: string; label: string; configured: boolean; status: string }>>('/auth/providers'),
  register: (body: any) => p3Fetch('/auth/register', { method: 'POST', body: JSON.stringify(body) }),
  verifyEmail: (body: { token?: string; email?: string; code?: string }) => p3Fetch('/auth/verify-email', { method: 'POST', body: JSON.stringify(body) }),
  resendVerification: (email: string) => p3Fetch('/auth/resend-verification', { method: 'POST', body: JSON.stringify({ email }) }),
  login: (body: { email: string; password: string; rememberMe: boolean }) => p3Fetch<any>('/auth/login', { method: 'POST', body: JSON.stringify(body) }),
  verifyMfa: (body: { challenge: string; code: string; isRecovery: boolean }) => p3Fetch<any>('/auth/mfa/verify', { method: 'POST', body: JSON.stringify(body) }),
  forgotPassword: (email: string) => p3Fetch('/auth/forgot-password', { method: 'POST', body: JSON.stringify({ email }) }),
  resetPassword: (body: { token: string; password: string; confirmPassword: string }) => p3Fetch('/auth/reset-password', { method: 'POST', body: JSON.stringify(body) }),
  oauthStart: (provider: string, redirectTo = '/') => p3Fetch<{ authorizationUrl: string }>(`/auth/oauth/${provider}/start?redirectTo=${encodeURIComponent(redirectTo)}`),
  oauthCallback: (provider: string, state: string, code: string) => p3Fetch<any>(`/auth/oauth/${provider}/callback`, { method: 'POST', body: JSON.stringify({ state, code }) }),

  // Authenticated Security
  logout: () => p3Fetch('/auth/logout', { method: 'POST' }),
  logoutAll: () => p3Fetch('/auth/logout-all', { method: 'POST' }),
  changePassword: (body: { currentPassword: string; newPassword: string; confirmPassword: string }) => p3Fetch('/auth/password/change', { method: 'POST', body: JSON.stringify(body) }),
  changeEmail: (body: { newEmail: string; currentPassword: string }) => p3Fetch<any>('/auth/email/change', { method: 'POST', body: JSON.stringify(body) }),
  passkeys: () => p3Fetch<any[]>('/auth/passkeys'),
  passkeyFinish: (challengeId: string, name: string, credential: any) =>
    p3Fetch<any>(`/auth/passkeys/register/finish?challengeId=${encodeURIComponent(challengeId)}&name=${encodeURIComponent(name)}`, { method: 'POST', body: JSON.stringify(credential) }),
  passkeyLoginBegin: (email: string) => p3Fetch<any>('/auth/passkeys/login/begin', { method: 'POST', body: JSON.stringify({ email }) }),
  passkeyLoginFinish: (challengeId: string, assertion: any, rememberMe = false) =>
    p3Fetch<any>(`/auth/passkeys/login/finish?challengeId=${encodeURIComponent(challengeId)}&rememberMe=${rememberMe}`, { method: 'POST', body: JSON.stringify(assertion) }),
  securitySummary: () => p3Fetch<any>('/auth/security'),
  sessions: () => p3Fetch<any[]>('/auth/sessions'),
  revokeSession: (id: string) => p3Fetch(`/auth/sessions/${id}`, { method: 'DELETE' }),
  loginHistory: () => p3Fetch<any[]>('/auth/login-history'),
  mfaBegin: (friendlyName = 'Authenticator App') => p3Fetch<any>('/auth/mfa/enroll/begin', { method: 'POST', body: JSON.stringify({ friendlyName }) }),
  mfaConfirm: (factorId: string, code: string) => p3Fetch<{ mfaEnabled: boolean; recoveryCodes: string[] }>('/auth/mfa/enroll/confirm', { method: 'POST', body: JSON.stringify({ factorId, code }) }),
  mfaDisable: () => p3Fetch('/auth/mfa/disable', { method: 'POST' }),
  regenerateCodes: () => p3Fetch<{ recoveryCodes: string[] }>('/auth/mfa/recovery-codes/regenerate', { method: 'POST' }),
  passkeyBegin: () => p3Fetch<any>('/auth/passkeys/register/begin', { method: 'POST' }),
  passkeyDelete: (id: string) => p3Fetch(`/auth/passkeys/${id}`, { method: 'DELETE' }),
  oauthDisconnect: (provider: string) => p3Fetch(`/auth/oauth/${provider}`, { method: 'DELETE' }),

  // Organizations & Onboarding
  createOrg: (body: any) => p3Fetch<any>('/organizations', { method: 'POST', body: JSON.stringify(body) }),
  switchOrg: (organizationId: string) => p3Fetch<any>('/organizations/switch', { method: 'POST', body: JSON.stringify({ organizationId }) }),
  orgSettings: () => p3Fetch<any>('/organizations/settings'),
  updateOrgSettings: (body: any) => p3Fetch<any>('/organizations/settings', { method: 'PATCH', body: JSON.stringify(body) }),
  onboarding: () => p3Fetch<any>('/organizations/onboarding'),
  onboardingDetailed: () => p3Fetch<any>('/organizations/onboarding/status'),
  updateOnboarding: (step: string, done: boolean) => p3Fetch<any>('/organizations/onboarding', { method: 'PATCH', body: JSON.stringify({ step, done }) }),

  // People, Depts, Teams, Invitations
  departments: (includeArchived = false) => p3Fetch<any[]>(`/departments?includeArchived=${includeArchived}`),
  departmentDetail: (id: string) => p3Fetch<any>(`/departments/${id}`),
  createDepartment: (body: { name: string; code: string; description?: string }) => p3Fetch<any>('/departments', { method: 'POST', body: JSON.stringify(body) }),
  updateDepartment: (id: string, body: { name?: string; description?: string; managerUserId?: string }) => p3Fetch(`/departments/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  assignDeptMember: (id: string, userId: string) => p3Fetch(`/departments/${id}/members`, { method: 'POST', body: JSON.stringify({ userId }) }),
  removeDeptMember: (id: string, userId: string) => p3Fetch(`/departments/${id}/members/${userId}`, { method: 'DELETE' }),
  deptArchiveImpact: (id: string) => p3Fetch<any>(`/departments/${id}/archive-impact`),
  archiveDepartment: (id: string, reassignToDepartmentId = '') => p3Fetch(`/departments/${id}/archive`, { method: 'POST', body: JSON.stringify({ reassignToDepartmentId }) }),
  restoreDepartment: (id: string) => p3Fetch(`/departments/${id}/restore`, { method: 'POST' }),

  teams: (params: { includeArchived?: boolean; q?: string; departmentId?: string; sort?: string } = {}) => {
    const sp = new URLSearchParams();
    if (params.includeArchived) sp.set('includeArchived', 'true');
    if (params.q) sp.set('q', params.q);
    if (params.departmentId) sp.set('departmentId', params.departmentId);
    if (params.sort) sp.set('sort', params.sort);
    const qs = sp.toString();
    return p3Fetch<any[]>(`/teams${qs ? '?' + qs : ''}`);
  },
  teamDetail: (id: string) => p3Fetch<any>(`/teams/${id}`),
  createTeam: (body: { key: string; name: string; description?: string }) => p3Fetch<any>('/teams', { method: 'POST', body: JSON.stringify(body) }),
  updateTeam: (id: string, body: { name?: string; description?: string; leadUserId?: string; departmentId?: string }) => p3Fetch(`/teams/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  addTeamMember: (id: string, userId: string, teamRole: 'member' | 'lead' = 'member') => p3Fetch(`/teams/${id}/members`, { method: 'POST', body: JSON.stringify({ userId, teamRole }) }),
  removeTeamMember: (id: string, userId: string) => p3Fetch(`/teams/${id}/members/${userId}`, { method: 'DELETE' }),
  archiveTeam: (id: string) => p3Fetch(`/teams/${id}/archive`, { method: 'POST' }),
  restoreTeam: (id: string) => p3Fetch(`/teams/${id}/restore`, { method: 'POST' }),

  employees: (q = '', status = '') => p3Fetch<any[]>(`/employees?q=${encodeURIComponent(q)}&status=${encodeURIComponent(status)}`),
  employee: (userId: string) => p3Fetch<any>(`/employees/${userId}`),
  employeeDetails: (userId: string) => p3Fetch<any>(`/employees/${userId}/details`),
  updateEmployee: (userId: string, body: Record<string, any>) =>
    p3Fetch(`/employees/${userId}`, { method: 'PATCH', body: JSON.stringify(body) }),
  removeEmployee: (userId: string, reason: string) =>
    p3Fetch(`/employees/${userId}`, { method: 'DELETE', body: JSON.stringify({ reason }) }),
  assignSecondaryRole: (userId: string, roleKey: string) =>
    p3Fetch(`/employees/${userId}/roles`, { method: 'POST', body: JSON.stringify({ roleKey }) }),
  removeSecondaryRole: (userId: string, roleKey: string) =>
    p3Fetch(`/employees/${userId}/roles/${encodeURIComponent(roleKey)}`, { method: 'DELETE' }),
  changeMemberRole: (userId: string, roleKey: string) => p3Fetch(`/employees/${userId}/role`, { method: 'PATCH', body: JSON.stringify({ roleKey }) }),
  employeeAssignments: (userId: string) => p3Fetch<any>(`/employees/${userId}/assignments`),
  batchReassignTasks: (userId: string, body: { items: Array<{ workItemId: string; toUserId: string | null; expectedUpdatedAt?: string }>; projectLeadTransfers?: Array<{ projectId: string; toUserId: string | null }> }) =>
    p3Fetch<any>(`/employees/${userId}/reassign-tasks/batch`, { method: 'POST', body: JSON.stringify(body) }),
  reassignTasks: (userId: string, toUserId: string) => p3Fetch<any>(`/employees/${userId}/reassign-tasks`, { method: 'POST', body: JSON.stringify({ toUserId }) }),
  memberLifecycle: (userId: string, action: 'suspend' | 'reactivate' | 'offboard', reason: string) =>
    p3Fetch(`/employees/${userId}/lifecycle`, { method: 'POST', body: JSON.stringify({ action, reason }) }),
  invitations: () => p3Fetch<any[]>('/invitations'),
  createInvitation: (body: any) => p3Fetch('/invitations', { method: 'POST', body: JSON.stringify(body) }),
  resendInvitation: (id: string) => p3Fetch(`/invitations/${id}/resend`, { method: 'POST' }),
  bulkPreview: (csv: string) => p3Fetch<any>('/invitations/bulk-preview', { method: 'POST', body: JSON.stringify({ csv }) }),
  bulkCommit: (csv: string) => p3Fetch<any>('/invitations/bulk-commit', { method: 'POST', body: JSON.stringify({ csv }) }),
  acceptInvitation: (token: string) => p3Fetch<any>('/invitations/accept', { method: 'POST', body: JSON.stringify({ token }) }),
  revokeInvitation: (id: string) => p3Fetch(`/invitations/${id}`, { method: 'DELETE' }),

  // RBAC, Field Perms, Project Roles, Ownership & Audit
  roles: () => p3Fetch<any[]>('/rbac/roles'),
  permissions: () => p3Fetch<any[]>('/rbac/permissions'),
  createCustomRole: (body: { key: string; name: string; description?: string; permissions: string[] }) =>
    p3Fetch('/rbac/roles', { method: 'POST', body: JSON.stringify(body) }),
  updateCustomRolePermissions: (roleKey: string, permissions: string[]) =>
    p3Fetch(`/rbac/roles/${encodeURIComponent(roleKey)}/permissions`, { method: 'PUT', body: JSON.stringify({ permissions }) }),
  fieldCatalog: () => p3Fetch<any[]>('/rbac/field-catalog'),
  fieldPermissions: () => p3Fetch<any[]>('/rbac/field-permissions'),
  saveFieldPermission: (body: { roleKey: string; resourceType: string; fieldName: string; accessLevel: string }) =>
    p3Fetch('/rbac/field-permissions', { method: 'PUT', body: JSON.stringify(body) }),
  bulkFieldPermissions: (updates: Array<{ roleKey: string; resourceType: string; fieldName: string; accessLevel: string }>) =>
    p3Fetch<any>('/rbac/field-permissions/bulk', { method: 'POST', body: JSON.stringify({ updates }) }),
  resetFieldPermission: (roleKey: string, resourceType: string, fieldName: string) =>
    p3Fetch(`/rbac/field-permissions/${encodeURIComponent(roleKey)}/${encodeURIComponent(resourceType)}/${encodeURIComponent(fieldName)}`, { method: 'DELETE' }),
  projectRoles: (projectId: string) => p3Fetch<any[]>(`/projects/${projectId}/roles`),
  saveProjectRole: (projectId: string, body: { userId: string; projectRole: string }) =>
    p3Fetch(`/projects/${projectId}/roles`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteProjectRole: (projectId: string, userId: string) =>
    p3Fetch(`/projects/${projectId}/roles/${userId}`, { method: 'DELETE' }),
  initiateTransfer: (toUserId: string, reason: string) => p3Fetch<any>('/ownership-transfer', { method: 'POST', body: JSON.stringify({ toUserId, reason }) }),
  acceptTransfer: (token: string) => p3Fetch('/ownership-transfer/accept', { method: 'POST', body: JSON.stringify({ token }) }),
  auditLogs: () => p3Fetch<any[]>('/audit-logs'),
  devMailCapture: () => p3Fetch<any[]>('/dev/mail-capture'),
};
