export type RoleKey =
  | 'owner'
  | 'admin'
  | 'project_manager'
  | 'team_lead'
  | 'developer'
  | 'qa_engineer'
  | 'devops_engineer'
  | 'support_agent'
  | 'client';

export type ProjectStatus = 'planned' | 'active' | 'at_risk' | 'delayed' | 'completed' | 'archived';
export type ProjectPriority = 'low' | 'medium' | 'high' | 'critical';
export type ProjectVisibility = 'private' | 'internal' | 'client_visible';
export type ProjectTemplate =
  | 'software_development'
  | 'kanban'
  | 'scrum'
  | 'bug_tracking'
  | 'customer_support'
  | 'business_operations'
  | 'blank';

export type WorkItemPriority = 'low' | 'medium' | 'high' | 'critical';
export type WorkItemSeverity = 'minor' | 'major' | 'critical' | 'blocker';

export interface ResponseMeta {
  requestId: string;
  page?: number;
  pageSize?: number;
  total?: number;
  hasMore?: boolean;
  cached?: boolean;
}

export interface ApiEnvelope<T> {
  data: T;
  meta: ResponseMeta;
}

export interface ApiErrorBody {
  code: string;
  message: string;
  fields?: Record<string, string>;
  details?: Record<string, unknown>;
}

export interface ApiErrorEnvelope {
  error: ApiErrorBody;
  meta: ResponseMeta;
}

export interface Organization {
  id: string;
  name: string;
  slug: string;
  description: string | null;
  createdAt: string;
  updatedAt: string;
}

export interface UserSummary {
  id: string;
  email: string;
  fullName: string;
  displayName: string;
  avatarUrl: string | null;
  jobTitle: string | null;
  department: string | null;
}

export interface CurrentUserContext {
  user: UserSummary;
  organization: Organization;
  membershipId: string;
  roleKey: RoleKey;
  roleName: string;
  capabilities: string[];
  environment: 'development' | 'testing' | 'staging' | 'production';
  devMode: boolean;
  aiEnabled: boolean;
}

export interface OrganizationMember {
  membershipId: string;
  user: UserSummary;
  roleKey: RoleKey;
  roleName: string;
  status: string;
  joinedAt: string;
}

export interface Team {
  id: string;
  organizationId: string;
  name: string;
  key: string;
  description: string | null;
}

export interface Project {
  id: string;
  organizationId: string;
  key: string;
  name: string;
  description: string;
  category: string;
  template: ProjectTemplate;
  status: ProjectStatus;
  priority: ProjectPriority;
  visibility: ProjectVisibility;
  leadId: string | null;
  leadName: string | null;
  clientName: string | null;
  workflowId: string;
  startDate: string | null;
  targetDate: string | null;
  plannedProgressPct: number;
  actualProgressPct: number;
  openItemsCount: number;
  criticalBugsCount: number;
  blockedItemsCount: number;
  version: number;
  createdAt: string;
  updatedAt: string;
  archivedAt: string | null;
}

export interface CreateProjectInput {
  key: string;
  name: string;
  description?: string;
  category?: string;
  template?: ProjectTemplate;
  priority?: ProjectPriority;
  visibility?: ProjectVisibility;
  status?: ProjectStatus;
  leadId?: string | null;
  clientName?: string | null;
  startDate?: string | null;
  targetDate?: string | null;
}

export interface UpdateProjectInput {
  name?: string;
  description?: string;
  category?: string;
  priority?: ProjectPriority;
  visibility?: ProjectVisibility;
  status?: ProjectStatus;
  leadId?: string | null;
  clientName?: string | null;
  startDate?: string | null;
  targetDate?: string | null;
  version: number;
}

export interface WorkType {
  id: string;
  key: string;
  name: string;
  color: string;
  icon: string;
}

export interface WorkflowStatus {
  id: string;
  workflowId: string;
  key: string;
  name: string;
  category: 'todo' | 'in_progress' | 'review' | 'done';
  color: string;
  position: number;
  isInitial: boolean;
  isTerminal: boolean;
}

export interface WorkflowTransition {
  id: string;
  fromStatusId: string | null;
  toStatusId: string;
  toStatusKey: string;
  toStatusName: string;
  name: string;
}

export interface Label {
  id: string;
  name: string;
  color: string;
}

export interface WorkItem {
  id: string;
  organizationId: string;
  projectId: string;
  projectKey: string;
  projectName: string;
  itemNumber: number;
  key: string;
  workTypeId: string;
  workTypeKey: string;
  workTypeName: string;
  statusId: string;
  statusKey: string;
  statusName: string;
  statusCategory: 'todo' | 'in_progress' | 'review' | 'done';
  summary: string;
  description: string;
  acceptanceCriteria: string;
  priority: WorkItemPriority;
  severity: WorkItemSeverity;
  isBlocked: boolean;
  blockedReason: string | null;
  parentId: string | null;
  primaryOwnerId: string | null;
  primaryOwnerName: string | null;
  reporterId: string | null;
  reporterName: string | null;
  reviewerId: string | null;
  qaOwnerId: string | null;
  component: string | null;
  sprintName: string | null;
  releaseVersion: string | null;
  startDate: string | null;
  dueDate: string | null;
  storyPoints: number | null;
  originalEstimateMinutes: number | null;
  remainingEstimateMinutes: number | null;
  timeSpentMinutes: number | null;
  boardPosition: number;
  commentsCount: number;
  subtasksCount: number;
  subtasksDoneCount: number;
  labels: Label[];
  contributors: UserSummary[];
  version: number;
  createdAt: string;
  updatedAt: string;
}

export interface CreateWorkItemInput {
  projectId: string;
  workTypeKey: string;
  summary: string;
  description?: string;
  acceptanceCriteria?: string;
  priority?: WorkItemPriority;
  severity?: WorkItemSeverity;
  isBlocked?: boolean;
  blockedReason?: string | null;
  parentId?: string | null;
  primaryOwnerId?: string | null;
  reviewerId?: string | null;
  qaOwnerId?: string | null;
  component?: string | null;
  sprintName?: string | null;
  releaseVersion?: string | null;
  startDate?: string | null;
  dueDate?: string | null;
  storyPoints?: number | null;
  originalEstimateMinutes?: number | null;
  labels?: string[];
}

export interface UpdateWorkItemInput {
  summary?: string;
  description?: string;
  acceptanceCriteria?: string;
  priority?: WorkItemPriority;
  severity?: WorkItemSeverity;
  isBlocked?: boolean;
  blockedReason?: string | null;
  parentId?: string | null;
  primaryOwnerId?: string | null;
  reviewerId?: string | null;
  qaOwnerId?: string | null;
  component?: string | null;
  sprintName?: string | null;
  releaseVersion?: string | null;
  startDate?: string | null;
  dueDate?: string | null;
  storyPoints?: number | null;
  originalEstimateMinutes?: number | null;
  remainingEstimateMinutes?: number | null;
  timeSpentMinutes?: number | null;
  version: number;
}

export interface TransitionWorkItemInput {
  toStatusId: string;
  comment?: string;
  version: number;
}

export interface Comment {
  id: string;
  workItemId: string;
  authorId: string;
  authorName: string;
  body: string;
  isInternal: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface WorkItemHistoryEntry {
  id: string;
  kind: 'status_change' | 'revision' | 'activity';
  actorName: string;
  summary: string;
  fromValue: string | null;
  toValue: string | null;
  version: number | null;
  createdAt: string;
}

export interface Board {
  id: string;
  organizationId: string;
  projectId: string | null;
  projectKey: string | null;
  name: string;
  description: string | null;
  isDefault: boolean;
  columns: BoardColumn[];
}

export interface BoardColumn {
  id: string;
  boardId: string;
  key: string;
  name: string;
  position: number;
  wipLimit: number | null;
  isCollapsed: boolean;
  statusIds: string[];
  defaultStatusId: string;
}

export interface MoveBoardItemInput {
  workItemId: string;
  targetColumnId: string;
  targetPosition: number;
  version: number;
}

export interface DashboardSummary {
  totalProjects: number;
  activeProjects: number;
  delayedProjects: number;
  atRiskProjects: number;
  completedProjects: number;
  totalEmployees: number;
  openWorkItems: number;
  openBugs: number;
  overdueTasks: number;
  criticalBugs: number;
  blockedItems: number;
  inProgressItems: number;
  doneItems: number;
  pendingApprovalsSample: number;
  statusBreakdown: Array<{ statusKey: string; statusName: string; count: number }>;
  priorityBreakdown: Array<{ priority: string; count: number }>;
  isCached: boolean;
  generatedAt: string;
}

export interface OutboxStatus {
  pendingCount: number;
  processingCount: number;
  publishedCount: number;
  failedCount: number;
  processedEvents: number;
  oldestPendingSeconds: number | null;
  recentFailures: Array<{
    id: string;
    eventType: string;
    attempts: number;
    lastError: string | null;
    createdAt: string;
  }>;
}

export interface ProjectProgressRow {
  projectId: string;
  projectKey: string;
  projectName: string;
  clientName: string | null;
  leadName: string | null;
  status: ProjectStatus;
  priority: ProjectPriority;
  startDate: string | null;
  targetDate: string | null;
  plannedProgressPct: number;
  actualProgressPct: number;
  progressGapPct: number;
  totalItems: number;
  doneItems: number;
  criticalBugs: number;
  blockedItems: number;
  riskLevel: 'low' | 'medium' | 'high' | 'critical';
}

export interface ActivityEntry {
  id: string;
  entityType: string;
  entityId: string;
  entityKey: string | null;
  action: string;
  actorName: string;
  summary: string;
  createdAt: string;
}

export interface SearchResult {
  projects: Array<{ id: string; key: string; name: string; status: ProjectStatus }>;
  workItems: Array<{
    id: string;
    key: string;
    summary: string;
    projectKey: string;
    statusName: string;
    priority: WorkItemPriority;
  }>;
  users: Array<{ id: string; displayName: string; email: string; roleName: string }>;
  labels: Array<{ id: string; name: string; color: string }>;
}

export interface NotificationItem {
  id: string;
  kind: string;
  title: string;
  body: string;
  entityType: string | null;
  entityId: string | null;
  isRead: boolean;
  readAt: string | null;
  createdAt: string;
}

export interface UserPreferences {
  theme: 'light' | 'dark' | 'system';
  reducedMotion: 'no-preference' | 'reduce';
  sidebarCollapsed: boolean;
  pinnedRoutes: string[];
  locale: 'en' | 'hi' | 'pa';
  density: 'comfortable' | 'compact';
  updatedAt: string;
}

export interface RealtimeEvent {
  type: string;
  organizationId: string;
  entityType: string;
  entityId: string;
  payload: Record<string, unknown>;
  timestamp: string;
}

export interface HealthStatus {
  status: 'ok' | 'degraded' | 'unavailable';
  service: string;
  version: string;
  environment?: string;
  checks?: Record<string, { status: string; message?: string; latencyMs?: number }>;
  timestamp: string;
}
