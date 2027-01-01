import { Suspense, lazy } from 'react';
import { createBrowserRouter } from 'react-router-dom';
import { AppLayout } from '@/layouts/AppLayout';
import { Skeleton } from '@/components/ui';
import { LandingPreviewPage, PlannedFeaturePage } from '@/pages/PreviewPages';
import {
  AccountRecoveryPage, ForgotPasswordPage, LoginPage, MFAEnrollPage, MFAVerifyPage,
  OAuthCallbackPage, PasskeyRegisterPage, PasswordResetSuccessPage, RecoveryCodePage,
  RegisterPage, ResendVerificationPage, ResetPasswordPage, VerifyEmailPage, WelcomePage,
} from '@/pages/phase3/AuthPages';
import {
  AcceptInvitationPage, AccessDeniedPage, AccountSuspendedPage, ChooseOrganizationPage,
  CreateOrganizationPage, InvitationExpiredPage, InvitationRevokedPage, JoinOrganizationPage,
  OnboardingPage, SessionExpiredPage,
} from '@/pages/phase3/OrgOnboardingPages';
import {
  ActiveDevicesPage, AuditLogsPage, ConnectedAccountsPage, DevMailCapturePage,
  EmployeeDirectoryAdminPage, LoginHistoryPage, OrganizationSettingsPage, OwnershipTransferPage,
  RolesPermissionsPage, SecuritySettingsPage,
} from '@/pages/phase3/SecurityAdminPages';
import {
  DepartmentManagementPage, EmployeeDetailsPage, TeamManagementPage,
} from '@/pages/phase3/EmployeeAndOrgAdminPages';
import {
  FieldPermissionsEditorPage, ProjectRolesEditorPage,
} from '@/pages/phase3/RBACAdminPages';
import {
  BacklogPage, CustomFieldsPage, MilestonesPage, ProjectTemplatesPage,
  SavedViewsPage, SprintsPage, TimeTrackingPage, TrashRecoveryPage, WorkflowBuilderPage,
} from '@/pages/phase4/Phase4CorePages';
import {
  BulkOperationsPage, CalendarPage, DependenciesPage, StructuredSearchPage, TimelinePage,
} from '@/pages/phase4/Phase4AdvancedPages';
import { ProjectWizardPage } from '@/pages/phase4/ProjectWizardPage';

const OwnerDashboardPage = lazy(() => import('@/pages/OwnerDashboardPage'));
const DeveloperDashboardPage = lazy(() => import('@/pages/DeveloperDashboardPage'));
const ProjectManagerDashboardPage = lazy(() => import('@/pages/ProjectManagerDashboardPage'));
const ClientPortalPage = lazy(() => import('@/pages/ClientPortalPage'));
const ProjectsPage = lazy(() => import('@/pages/ProjectsPage'));
const ProjectDetailPage = lazy(() => import('@/pages/ProjectDetailPage'));
const WorkItemsPage = lazy(() => import('@/pages/WorkItemsPage'));
const KanbanBoardPage = lazy(() => import('@/pages/KanbanBoardPage'));
const DiagnosticsPage = lazy(() => import('@/pages/DiagnosticsPage'));
const NotificationsPage = lazy(() => import('@/pages/NotificationsPage'));
const EmployeesPage = lazy(() => import('@/pages/EmployeesPage'));
const PersonalSettingsPage = lazy(() => import('@/pages/PersonalSettingsPage'));
const ActivityPage = lazy(() => import('@/pages/ActivityPage'));
const ShowcasePage = lazy(() => import('@/pages/ShowcasePage'));

function RouteLoader({ children }: { children: React.ReactNode }) {
  return <Suspense fallback={<Skeleton className="h-64 w-full" />}>{children}</Suspense>;
}

const preview = (
  title: string,
  phase: string,
  description: string,
  dependency: string,
  capabilities: string[],
  disabledActions?: string[],
) => (
  <PlannedFeaturePage
    spec={{ title, phase, description, dependency, capabilities, disabledActions }}
  />
);

export const router = createBrowserRouter([
  // Standalone Phase 3 Auth & Onboarding routes (clean two-column layout)
  { path: '/welcome', element: <WelcomePage /> },
  { path: '/login', element: <LoginPage /> },
  { path: '/register', element: <RegisterPage /> },
  { path: '/verify-email', element: <VerifyEmailPage /> },
  { path: '/resend-verification', element: <ResendVerificationPage /> },
  { path: '/forgot-password', element: <ForgotPasswordPage /> },
  { path: '/reset-password', element: <ResetPasswordPage /> },
  { path: '/password-reset-success', element: <PasswordResetSuccessPage /> },
  { path: '/oauth/callback', element: <OAuthCallbackPage /> },
  { path: '/mfa/verify', element: <MFAVerifyPage /> },
  { path: '/mfa/enroll', element: <MFAEnrollPage /> },
  { path: '/mfa/recovery', element: <RecoveryCodePage /> },
  { path: '/passkeys/register', element: <PasskeyRegisterPage /> },
  { path: '/account-recovery', element: <AccountRecoveryPage /> },
  { path: '/organizations/choose', element: <ChooseOrganizationPage /> },
  { path: '/organizations/new', element: <CreateOrganizationPage /> },
  { path: '/onboarding', element: <OnboardingPage /> },
  { path: '/organizations/join', element: <JoinOrganizationPage /> },
  { path: '/invitations/accept', element: <AcceptInvitationPage /> },
  { path: '/invitations/expired', element: <InvitationExpiredPage /> },
  { path: '/invitations/revoked', element: <InvitationRevokedPage /> },
  { path: '/access-denied', element: <AccessDeniedPage /> },
  { path: '/account-suspended', element: <AccountSuspendedPage /> },
  { path: '/session-expired', element: <SessionExpiredPage /> },

  {
    element: <AppLayout />,
    children: [
      { path: '/', element: <RouteLoader><OwnerDashboardPage /></RouteLoader> },
      { path: '/dashboards/developer', element: <RouteLoader><DeveloperDashboardPage /></RouteLoader> },
      { path: '/dashboards/pm', element: <RouteLoader><ProjectManagerDashboardPage /></RouteLoader> },
      { path: '/client-portal', element: <RouteLoader><ClientPortalPage /></RouteLoader> },
      { path: '/my-work', element: <RouteLoader><WorkItemsPage title="My Work" /></RouteLoader> },
      { path: '/inbox', element: <RouteLoader><NotificationsPage /></RouteLoader> },
      { path: '/notifications', element: <RouteLoader><NotificationsPage /></RouteLoader> },
      { path: '/activity', element: <RouteLoader><ActivityPage /></RouteLoader> },
      { path: '/favorites', element: <RouteLoader><ProjectsPage /></RouteLoader> },
      { path: '/projects', element: <RouteLoader><ProjectsPage /></RouteLoader> },
      { path: '/projects/:id', element: <RouteLoader><ProjectDetailPage /></RouteLoader> },
      { path: '/work-items', element: <RouteLoader><WorkItemsPage /></RouteLoader> },
      { path: '/bugs', element: <RouteLoader><WorkItemsPage bugsOnly title="Bug Center" /></RouteLoader> },
      { path: '/boards', element: <RouteLoader><KanbanBoardPage /></RouteLoader> },
      { path: '/employees', element: <EmployeeDirectoryAdminPage /> },
      { path: '/people/employees', element: <EmployeeDirectoryAdminPage /> },
      { path: '/people/employees/:id', element: <EmployeeDetailsPage /> },
      { path: '/people/teams', element: <TeamManagementPage /> },
      { path: '/people/departments', element: <DepartmentManagementPage /> },
      { path: '/employees-legacy', element: <RouteLoader><EmployeesPage /></RouteLoader> },
      { path: '/admin/diagnostics', element: <RouteLoader><DiagnosticsPage /></RouteLoader> },
      { path: '/admin/roles', element: <RolesPermissionsPage /> },
      { path: '/admin/field-permissions', element: <FieldPermissionsEditorPage /> },
      { path: '/admin/project-roles', element: <ProjectRolesEditorPage /> },
      { path: '/admin/settings', element: <OrganizationSettingsPage /> },
      { path: '/admin/ownership-transfer', element: <OwnershipTransferPage /> },
      { path: '/admin/audit', element: <AuditLogsPage /> },
      { path: '/admin/audit-logs', element: <AuditLogsPage /> },
      { path: '/admin/dev-mail', element: <DevMailCapturePage /> },
      { path: '/settings/profile', element: <RouteLoader><PersonalSettingsPage /></RouteLoader> },
      { path: '/settings/organization', element: <OrganizationSettingsPage /> },
      { path: '/settings/security', element: <SecuritySettingsPage /> },
      { path: '/settings/devices', element: <ActiveDevicesPage /> },
      { path: '/settings/login-history', element: <LoginHistoryPage /> },
      { path: '/settings/connected-accounts', element: <ConnectedAccountsPage /> },
      { path: '/showcase', element: <RouteLoader><ShowcasePage /></RouteLoader> },
      { path: '/landing', element: <LandingPreviewPage /> },

      // Phase 4 Live Modules
      { path: '/projects/new', element: <ProjectWizardPage /> },
      { path: '/projects/templates', element: <ProjectTemplatesPage /> },
      { path: '/backlog', element: <BacklogPage /> },
      { path: '/sprints', element: <SprintsPage /> },
      { path: '/milestones', element: <MilestonesPage /> },
      { path: '/admin/workflows', element: <WorkflowBuilderPage /> },
      { path: '/admin/custom-fields', element: <CustomFieldsPage /> },
      { path: '/time-tracking', element: <TimeTrackingPage /> },
      { path: '/saved-views', element: <SavedViewsPage /> },
      { path: '/admin/recycle-bin', element: <TrashRecoveryPage /> },
      { path: '/timeline', element: <TimelinePage /> },
      { path: '/calendar', element: <CalendarPage /> },
      { path: '/dependencies', element: <DependenciesPage /> },
      { path: '/bulk-operations', element: <BulkOperationsPage /> },
      { path: '/search', element: <StructuredSearchPage /> },

      // Honest navigable previews for future phases (Phases 5–12)
      { path: '/documents', element: preview('Project Documentation', 'Phase 4/8', 'Rich-text specs, ADRs, and linked engineering docs.', 'TipTap editor integration persists documents in Phase 4.', ['Versioned TipTap docs', 'Task & code references', 'Local-only sensitive doc tags']) },
      { path: '/roadmap', element: preview('Roadmap', 'Phase 7', 'Executive portfolio timeline across teams and quarters.', 'Depends on milestone and sprint baselines.', ['Multi-project timeline bars', 'Dependency highlights', 'Delivery confidence bands']) },
      { path: '/capacity', element: preview('Team Capacity', 'Phase 7', 'Availability-aware workload balancing without invasive surveillance.', 'Uses leave calendars and estimated effort only.', ['Leave-adjusted hours', 'Skill-based suggestions', 'Overload warnings']) },
      { path: '/resources', element: preview('Resource Planning', 'Phase 7', 'Cross-project staffing allocation and forecast.', 'Depends on Phase 7 capacity models.', ['Quarterly allocation matrix', 'Hiring gap signals', 'Role demand forecast']) },
      { path: '/risks', element: preview('Risk Center', 'Phase 7', 'Explainable schedule, budget, technical, and data-loss risks.', 'Every risk tracks evidence, severity, likelihood, and mitigation.', ['Schedule & budget risks', 'Scope creep detection', 'Knowledge concentration alerts'], ['Run AI Risk Scan']) },
      { path: '/engineering/repositories', element: preview('GitHub Repositories', 'Phase 5', 'Connected repositories via ProjectOS GitHub App.', 'No live GitHub App credentials are connected in Phase 2.', ['Org & repo mapping', 'Webhook HMAC verification', 'Rate-limit & retry health'], ['Connect GitHub App']) },
      { path: '/engineering/branches', element: preview('Branches', 'Phase 5', 'Task-linked Git branches and naming conventions.', 'Connect GitHub App in Phase 5.', ['One-click branch naming', 'Stale branch detection', 'Work item back-links'], ['Create Branch']) },
      { path: '/engineering/commits', element: preview('Commits', 'Phase 5', 'Commit linking with strict non-vanity progress rules.', 'Commit counts never equal developer productivity.', ['Key-matched commits', 'Author attribution', 'Change evidence logs']) },
      { path: '/engineering/pull-requests', element: preview('Pull Requests', 'Phase 5', 'PR reviews, CI status, and merge verification.', 'Merged code does not auto-mark production done.', ['Review turnaround SLA', 'CI check aggregation', 'Conflict alerts'], ['Open PR']) },
      { path: '/engineering/builds', element: preview('Builds & CI', 'Phase 5', 'Build outcomes and failed test artifact links.', 'Webhook listener ships in Phase 5.', ['CI status timelines', 'Flaky test trends', 'Log redaction before AI']) },
      { path: '/engineering/deployments', element: preview('Deployments', 'Phase 5', 'Environment promotions and rollback verification.', 'Rollback clears invalid completion claims automatically.', ['Staging/Prod deployment tracking', 'Release verification gates', 'Rollback audit records'], ['Trigger Deploy']) },
      { path: '/engineering/releases', element: preview('Releases', 'Phase 5', 'Release notes, readiness gates, and customer updates.', 'Requires QA sign-off and deployment verification.', ['Release checklists', 'Automated changelogs', 'Rollback plans']) },
      { path: '/testing/cases', element: preview('Test Cases', 'Phase 5', 'Manual and automated test specifications linked to tickets.', 'Supports synthetic pilot suites (STAR-501 RC regression).', ['Acceptance criteria linking', 'Regression suites', 'Coverage traceability']) },
      { path: '/testing/runs', element: preview('Test Runs', 'Phase 5', 'Execution history, screenshot diffs, and failure evidence.', 'Populated by QA and CI webhooks in Phase 5.', ['Pass/fail histories', 'Reopened bug linkage', 'Release gate checks']) },
      { path: '/monitoring/errors', element: preview('Error Monitoring', 'Phase 9', 'Sanitized error grouping, stack traces, and duplicate detection.', 'All sensitive PII (PAN/Aadhaar/tokens) is redacted locally first.', ['PII redaction pipeline', 'Duplicate error clustering', 'Affected customer counts']) },
      { path: '/ai/assistant', element: preview('AI Assistant', 'Phase 9', 'Authorized multilingual assistant (English, Hindi, Hinglish, Punjabi).', 'AI_PROVIDER=disabled by default. Python FastAPI redaction service is ready.', ['Evidence-linked answers', 'Explicit fact vs hypothesis separation', 'Zero raw PAN/Aadhaar egress'], ['Ask AI Assistant']) },
      { path: '/ai/suggestions', element: preview('AI Suggestions', 'Phase 9', 'Human-reviewed triage, root-cause hypotheses, and sprint drafts.', 'Requires human approval before any write action.', ['Root cause hypotheses', 'Regression test suggestions', 'Cost-per-case tracking']) },
      { path: '/automation', element: preview('Automation Builder', 'Phase 9', 'Visual triggers, conditions, dry runs, and loop prevention.', 'Addresses AUTO-2345 & AUTO-2527 usage transparency.', ['Visual rule builder', 'Dry-run simulation', 'Quota & cost alerts', 'Execution history'], ['Publish Rule']) },
      { path: '/clients', element: preview('Clients', 'Phase 10', 'External customer accounts with strict tenant isolation.', 'Separate internal and client-visible projections.', ['Client contacts & SLAs', 'Approval queues', 'Contract milestones']) },
      { path: '/finance', element: preview('Finance Dashboard', 'Phase 10', 'Project budgets, actual expenses, invoices, and profitability.', 'Sample preview only — no financial ledger connected yet.', ['Estimated vs actual cost', 'Cloud & AI API spend', 'Budget overrun alerts']) },
      { path: '/finance/invoices', element: preview('Invoices & Payments', 'Phase 10', 'Server-authoritative invoice numbering and payment tracking.', 'Addresses BILL-101 duplicate invoice prevention.', ['Sequential org invoice IDs', 'PDF exports (EN/HI/PA)', 'Pending payment reminders'], ['Generate Invoice']) },
      { path: '/subscriptions', element: preview('Subscription Manager', 'Phase 10', 'Separates ProjectOS billing from external SaaS renewals tracked by the company.', 'No automatic purchase or cancellation without authorization.', ['Active vs inactive seats', 'Renewal alerts', 'Duplicate SaaS detection']) },
      { path: '/leave-calendar', element: preview('Leave Calendar', 'Phase 7', 'Team leave & holiday overlays for accurate delivery planning.', 'No invasive activity tracking or surveillance.', ['Regional holiday import', 'Capacity adjustment', 'Approval workflow']) },
      { path: '/support', element: preview('Customer Support Portal', 'Phase 6', 'Email-to-ticket, duplicate prevention, and SLA tracking.', 'Addresses JSDCLOUD-9235 & JSDCLOUD-14481.', ['Thread deduplication', 'Accurate SLA timers', 'Engineering bug linking']) },
      { path: '/support/feedback', element: preview('Customer Feedback', 'Phase 6', 'Structured feedback tied to releases and change requests.', 'Enables CSAT and pilot evaluation tracking.', ['Release satisfaction scores', 'Change request intake', 'Verified fix confirmation']) },
      { path: '/reports', element: preview('Reports & Analytics', 'Phase 7', 'Cycle time, lead time, cumulative flow, and time-in-status reports.', 'Addresses JRACLOUD-63103 & JRACLOUD-90470.', ['Time in status', 'Sprint estimate history', 'Cumulative flow diagrams']) },
      { path: '/import-export', element: preview('Data Import & Export', 'Phase 11', 'Asynchronous CSV, Excel, JSON, PDF, and ZIP exports.', 'Addresses JRACLOUD-95225 large Excel export timeouts.', ['Background export jobs', 'Full history preservation', 'Jira/CSV importer'], ['Start Export']) },
      { path: '/integrations', element: preview('Integration Center', 'Phase 5–11', 'GitHub, GitLab, Bitbucket, VS Code, MCP, Email, Slack, Teams, Webhooks.', 'No external integrations are live in Phase 2.', ['OAuth & scoped tokens', 'Webhook retry queues', 'Health & disconnect controls']) },
      { path: '/integrations/mcp', element: preview('MCP Server Management', 'Phase 8', 'Read-only default Model Context Protocol tools with tenant validation.', 'Zero unrestricted database or filesystem access.', ['15 read tools, 6 gated write tools', 'Per-token audit logs', 'Rate limiting'], ['Issue MCP Grant']) },
      { path: '/integrations/webhooks', element: preview('Webhooks', 'Phase 5', 'Signed outbound & inbound webhooks with dead-letter retry.', 'Backed by transactional outbox & processed_events.', ['HMAC-SHA256 signatures', 'Delivery inspection', 'Manual replay']) },
      { path: '/admin/backup', element: preview('Backup & Restore', 'Phase 12', 'Verified backups, point-in-time recovery, and restore drills.', 'Informed by the Atlassian April 2022 incident lessons.', ['Automated snapshots', 'Isolated restore verification', 'RTO/RPO drill tracking'], ['Trigger Restore']) },
      { path: '/help', element: preview('Help Center & Keyboard Shortcuts', 'Phase 2', 'Quick reference: Ctrl/Cmd+K opens search & command palette, C opens Quick Create, / focuses search, Esc closes topmost dialog.', 'All shortcuts respect text inputs and reduced motion preferences.', ['Ctrl/Cmd+K: Command Palette', 'C: Quick Create Work Item', '/: Focus Search', 'Esc: Close Modal or Drawer']) },
      { path: '*', element: preview('Page Not Found', 'Navigation', 'The requested route does not exist in ProjectOS.', 'Use the sidebar or Ctrl/Cmd+K to navigate.', ['Return to Overview (/)', 'Browse Projects (/projects)', 'Open Kanban Board (/boards)']) },
    ],
  },
]);
