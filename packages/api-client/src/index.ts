import type {
  ActivityEntry,
  ApiEnvelope,
  ApiErrorEnvelope,
  Board,
  Comment,
  CreateProjectInput,
  CreateWorkItemInput,
  CurrentUserContext,
  DashboardSummary,
  HealthStatus,
  MoveBoardItemInput,
  NotificationItem,
  Organization,
  OrganizationMember,
  OutboxStatus,
  Project,
  ProjectProgressRow,
  SearchResult,
  TransitionWorkItemInput,
  UpdateProjectInput,
  UpdateWorkItemInput,
  UserPreferences,
  WorkflowStatus,
  WorkflowTransition,
  WorkItem,
  WorkItemHistoryEntry,
  WorkType,
} from '@projectos/shared-types';

export class ApiClientError extends Error {
  public readonly status: number;
  public readonly code: string;
  public readonly requestId: string;
  public readonly fields?: Record<string, string>;
  public readonly details?: Record<string, unknown>;

  constructor(
    status: number,
    code: string,
    message: string,
    requestId: string,
    fields?: Record<string, string>,
    details?: Record<string, unknown>,
  ) {
    super(message);
    this.name = 'ApiClientError';
    this.status = status;
    this.code = code;
    this.requestId = requestId;
    this.fields = fields;
    this.details = details;
  }

  get isConflict(): boolean {
    return this.status === 409;
  }

  get isValidation(): boolean {
    return this.status === 400 || this.status === 422;
  }

  get isNetwork(): boolean {
    return this.status === 0;
  }
}

export interface ApiClientConfig {
  baseUrl: string;
  timeoutMs?: number;
  getDevUserId?: () => string | undefined;
  getDevOrgId?: () => string | undefined;
  fetchImpl?: typeof fetch;
}

export interface RequestOptions {
  signal?: AbortSignal;
  timeoutMs?: number;
  retries?: number;
  idempotencyKey?: string;
}

export interface WorkItemFilters {
  projectId?: string;
  statusId?: string;
  priority?: string;
  assignedTo?: string;
  isBlocked?: boolean;
  search?: string;
  sortBy?: 'updated_at' | 'created_at' | 'priority' | 'due_date' | 'item_number';
  sortDir?: 'asc' | 'desc';
  page?: number;
  pageSize?: number;
}

export class ProjectOSClient {
  private readonly baseUrl: string;
  private readonly defaultTimeoutMs: number;
  private readonly getDevUserId?: () => string | undefined;
  private readonly getDevOrgId?: () => string | undefined;
  private readonly fetchImpl: typeof fetch;

  constructor(config: ApiClientConfig) {
    this.baseUrl = config.baseUrl.replace(/\/+$/, '');
    this.defaultTimeoutMs = config.timeoutMs ?? 15000;
    this.getDevUserId = config.getDevUserId;
    this.getDevOrgId = config.getDevOrgId;
    this.fetchImpl = config.fetchImpl ?? globalThis.fetch.bind(globalThis);
  }

  private buildUrl(path: string, params?: Record<string, string | number | boolean | undefined>): string {
    const cleanPath = path.startsWith('/') ? path : `/${path}`;
    const url = new URL(`${this.baseUrl}${cleanPath}`, typeof window !== 'undefined' ? window.location.origin : 'http://localhost');
    if (params) {
      for (const [key, value] of Object.entries(params)) {
        if (value !== undefined && value !== '') {
          url.searchParams.set(key, String(value));
        }
      }
    }
    return url.toString();
  }

  private async request<T>(
    method: string,
    path: string,
    body?: unknown,
    params?: Record<string, string | number | boolean | undefined>,
    options: RequestOptions = {},
  ): Promise<ApiEnvelope<T>> {
    const isSafeMethod = method === 'GET' || method === 'HEAD';
    const maxRetries = options.retries ?? (isSafeMethod ? 1 : 0);
    const timeoutMs = options.timeoutMs ?? this.defaultTimeoutMs;
    const url = this.buildUrl(path, params);

    let lastError: unknown;

    for (let attempt = 0; attempt <= maxRetries; attempt++) {
      const controller = new AbortController();
      const timeoutId = setTimeout(() => controller.abort(new Error('Request timed out')), timeoutMs);

      const onExternalAbort = () => controller.abort(options.signal?.reason);
      if (options.signal) {
        if (options.signal.aborted) {
          clearTimeout(timeoutId);
          throw new ApiClientError(0, 'ABORTED', 'Request was cancelled.', 'client');
        }
        options.signal.addEventListener('abort', onExternalAbort, { once: true });
      }

      try {
        const headers: Record<string, string> = {
          Accept: 'application/json',
        };
        if (body !== undefined) {
          headers['Content-Type'] = 'application/json';
        }
        const devUserId = this.getDevUserId?.();
        const devOrgId = this.getDevOrgId?.();
        if (devUserId) headers['X-Dev-User-Id'] = devUserId;
        if (devOrgId) headers['X-Dev-Org-Id'] = devOrgId;
        if (options.idempotencyKey) headers['Idempotency-Key'] = options.idempotencyKey;

        const res = await this.fetchImpl(url, {
          method,
          headers,
          body: body !== undefined ? JSON.stringify(body) : undefined,
          signal: controller.signal,
        });

        clearTimeout(timeoutId);
        if (options.signal) options.signal.removeEventListener('abort', onExternalAbort);

        const requestId = res.headers.get('X-Request-Id') ?? 'unknown';

        if (res.status === 204) {
          return { data: undefined as T, meta: { requestId } };
        }

        const text = await res.text();
        let parsed: unknown = null;
        if (text) {
          try {
            parsed = JSON.parse(text);
          } catch {
            if (!res.ok) {
              throw new ApiClientError(res.status, 'HTTP_ERROR', `Request failed with status ${res.status}.`, requestId);
            }
          }
        }

        if (!res.ok) {
          const errEnv = parsed as ApiErrorEnvelope | null;
          const errBody = errEnv?.error;
          const err = new ApiClientError(
            res.status,
            errBody?.code ?? `HTTP_${res.status}`,
            errBody?.message ?? `Request failed (${res.status}).`,
            errEnv?.meta?.requestId ?? requestId,
            errBody?.fields,
            errBody?.details,
          );
          if (attempt < maxRetries && isSafeMethod && res.status >= 502 && res.status <= 504) {
            lastError = err;
            await new Promise((r) => setTimeout(r, 150 * (attempt + 1)));
            continue;
          }
          throw err;
        }

        return parsed as ApiEnvelope<T>;
      } catch (error) {
        clearTimeout(timeoutId);
        if (options.signal) options.signal.removeEventListener('abort', onExternalAbort);

        if (error instanceof ApiClientError) {
          throw error;
        }

        const isAbort = error instanceof Error && error.name === 'AbortError';
        const wrapped = new ApiClientError(
          0,
          isAbort ? (options.signal?.aborted ? 'ABORTED' : 'TIMEOUT') : 'NETWORK_ERROR',
          isAbort
            ? options.signal?.aborted
              ? 'Request was cancelled.'
              : 'The server took too long to respond. Please retry.'
            : 'Unable to reach the ProjectOS API server.',
          'client',
        );

        if (attempt < maxRetries && isSafeMethod && !options.signal?.aborted) {
          lastError = wrapped;
          await new Promise((r) => setTimeout(r, 150 * (attempt + 1)));
          continue;
        }
        throw wrapped;
      }
    }

    throw lastError ?? new ApiClientError(0, 'UNKNOWN_ERROR', 'Unexpected API error.', 'client');
  }

  // Health (relative to origin root, not /api/v1)
  async getHealth(kind: 'live' | 'ready' = 'ready', opts?: RequestOptions): Promise<HealthStatus> {
    const origin = this.baseUrl.replace(/\/api\/v1$/, '');
    const res = await this.fetchImpl(`${origin}/health/${kind}`, { signal: opts?.signal });
    return (await res.json()) as HealthStatus;
  }

  // Workspace
  me(opts?: RequestOptions) {
    return this.request<CurrentUserContext>('GET', '/me', undefined, undefined, opts);
  }
  listOrganizations(opts?: RequestOptions) {
    return this.request<Organization[]>('GET', '/organizations', undefined, undefined, opts);
  }
  getOrganization(organizationId: string, opts?: RequestOptions) {
    return this.request<Organization>('GET', `/organizations/${organizationId}`, undefined, undefined, opts);
  }
  listOrganizationMembers(organizationId: string, opts?: RequestOptions) {
    return this.request<OrganizationMember[]>('GET', `/organizations/${organizationId}/members`, undefined, undefined, opts);
  }

  // Metadata
  listWorkTypes(opts?: RequestOptions) {
    return this.request<WorkType[]>('GET', '/metadata/work-types', undefined, undefined, opts);
  }
  listStatuses(workflowId?: string, opts?: RequestOptions) {
    return this.request<WorkflowStatus[]>('GET', '/metadata/statuses', undefined, { workflowId }, opts);
  }

  // Projects
  listProjects(
    params?: {
      status?: string;
      search?: string;
      includeArchived?: boolean;
      sortBy?: 'updated_at' | 'name' | 'key' | 'target_date' | 'priority';
      sortDir?: 'asc' | 'desc';
      page?: number;
      pageSize?: number;
    },
    opts?: RequestOptions,
  ) {
    return this.request<Project[]>('GET', '/projects', undefined, params, opts);
  }
  getProject(id: string, opts?: RequestOptions) {
    return this.request<Project>('GET', `/projects/${id}`, undefined, undefined, opts);
  }
  createProject(input: CreateProjectInput, opts?: RequestOptions) {
    return this.request<Project>('POST', '/projects', input, undefined, opts);
  }
  updateProject(id: string, input: UpdateProjectInput, opts?: RequestOptions) {
    return this.request<Project>('PATCH', `/projects/${id}`, input, undefined, opts);
  }
  archiveProject(id: string, version: number, opts?: RequestOptions) {
    return this.request<Project>('POST', `/projects/${id}/archive`, { version }, undefined, opts);
  }
  restoreProject(id: string, version: number, opts?: RequestOptions) {
    return this.request<Project>('POST', `/projects/${id}/restore`, { version }, undefined, opts);
  }
  getOutboxStatus(opts?: RequestOptions) {
    return this.request<OutboxStatus>('GET', '/admin/outbox/status', undefined, undefined, opts);
  }

  // Work Items
  listWorkItems(filters?: WorkItemFilters, opts?: RequestOptions) {
    return this.request<WorkItem[]>('GET', '/work-items', undefined, filters as Record<string, string | number | boolean | undefined>, opts);
  }
  getWorkItem(idOrKey: string, opts?: RequestOptions) {
    return this.request<WorkItem>('GET', `/work-items/${encodeURIComponent(idOrKey)}`, undefined, undefined, opts);
  }
  createWorkItem(input: CreateWorkItemInput, opts?: RequestOptions) {
    return this.request<WorkItem>('POST', '/work-items', input, undefined, opts);
  }
  updateWorkItem(id: string, input: UpdateWorkItemInput, opts?: RequestOptions) {
    return this.request<WorkItem>('PATCH', `/work-items/${id}`, input, undefined, opts);
  }
  getWorkItemHistory(id: string, opts?: RequestOptions) {
    return this.request<WorkItemHistoryEntry[]>('GET', `/work-items/${id}/history`, undefined, undefined, opts);
  }
  getWorkItemTransitions(id: string, opts?: RequestOptions) {
    return this.request<WorkflowTransition[]>('GET', `/work-items/${id}/transitions`, undefined, undefined, opts);
  }
  transitionWorkItem(id: string, input: TransitionWorkItemInput, opts?: RequestOptions) {
    return this.request<WorkItem>('POST', `/work-items/${id}/transitions`, input, undefined, opts);
  }

  // Comments
  listComments(workItemId: string, opts?: RequestOptions) {
    return this.request<Comment[]>('GET', `/work-items/${workItemId}/comments`, undefined, undefined, opts);
  }
  createComment(workItemId: string, body: string, isInternal = true, opts?: RequestOptions) {
    return this.request<Comment>('POST', `/work-items/${workItemId}/comments`, { body, isInternal }, undefined, opts);
  }

  // Boards
  listBoards(projectId?: string, opts?: RequestOptions) {
    return this.request<Board[]>('GET', '/boards', undefined, { projectId }, opts);
  }
  getBoard(id: string, opts?: RequestOptions) {
    return this.request<Board>('GET', `/boards/${id}`, undefined, undefined, opts);
  }
  getBoardItems(id: string, opts?: RequestOptions) {
    return this.request<WorkItem[]>('GET', `/boards/${id}/items`, undefined, undefined, opts);
  }
  moveBoardItem(boardId: string, input: MoveBoardItemInput, opts?: RequestOptions) {
    return this.request<WorkItem>('PATCH', `/boards/${boardId}/item-position`, input, undefined, opts);
  }

  // Dashboards
  getDashboardSummary(opts?: RequestOptions) {
    return this.request<DashboardSummary>('GET', '/dashboard/summary', undefined, undefined, opts);
  }
  getDashboardActivity(limit = 20, opts?: RequestOptions) {
    return this.request<ActivityEntry[]>('GET', '/dashboard/activity', undefined, { limit }, opts);
  }
  getDashboardProjectProgress(opts?: RequestOptions) {
    return this.request<ProjectProgressRow[]>('GET', '/dashboard/project-progress', undefined, undefined, opts);
  }

  // Search
  search(q: string, opts?: RequestOptions) {
    return this.request<SearchResult>('GET', '/search', undefined, { q }, opts);
  }

  // Notifications
  listNotifications(unreadOnly = false, opts?: RequestOptions) {
    return this.request<NotificationItem[]>('GET', '/notifications', undefined, { unreadOnly }, opts);
  }
  markNotificationRead(id: string, opts?: RequestOptions) {
    return this.request<NotificationItem>('PATCH', `/notifications/${id}/read`, {}, undefined, opts);
  }

  // Preferences
  getPreferences(opts?: RequestOptions) {
    return this.request<UserPreferences>('GET', '/preferences', undefined, undefined, opts);
  }
  updatePreferences(input: Partial<Omit<UserPreferences, 'updatedAt'>>, opts?: RequestOptions) {
    return this.request<UserPreferences>('PATCH', '/preferences', input, undefined, opts);
  }
}

export type * from '@projectos/shared-types';
