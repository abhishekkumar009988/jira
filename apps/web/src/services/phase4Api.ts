import { p3Fetch } from './phase3Api';

export type CustomFieldValue = {
  fieldKey: string;
  fieldType: 'string' | 'number' | 'boolean' | 'json';
  value: string | number | boolean | any;
};

export interface WorkItemCustomFields {
  [fieldKey: string]: CustomFieldValue;
}

// Work Item Custom Field Values
listWorkItemCustomFields: (workItemId: string) => p3Fetch<CustomFieldValue[]>,
upsertWorkItemCustomField: (workItemId: string, body: { fieldKey: string; fieldType: string; stringValue?: number; numberValue?: boolean; booleanValue?: string; jsonValue?: any }) => p3Fetch<any>,
removeWorkItemCustomField: (workItemId: string, fieldKey: string) => p3Fetch<any>,
  // Templates
  templates: () => p3Fetch<any[]>('/project-templates'),
  createTemplate: (body: { name: string; key?: string; description?: string; category?: string; method?: string }) =>
    p3Fetch<any>('/project-templates', { method: 'POST', body: JSON.stringify(body) }),

  // Favorites, Settings & Progress
  favoriteProject: (id: string) => p3Fetch(`/projects/${id}/favorite`, { method: 'POST' }),
  unfavoriteProject: (id: string) => p3Fetch(`/projects/${id}/favorite`, { method: 'DELETE' }),
  projectSettings: (id: string) => p3Fetch<any>(`/projects/${id}/settings`),
  updateProjectSettings: (id: string, body: any) =>
    p3Fetch(`/projects/${id}/settings`, { method: 'PATCH', body: JSON.stringify(body) }),
  projectProgress: (id: string) => p3Fetch<any>(`/projects/${id}/progress`),

  // Sprints & Backlog
  sprints: (projectId = '') => p3Fetch<any[]>(`/sprints${projectId ? `?projectId=${projectId}` : ''}`),
  createSprint: (body: { projectId: string; name: string; goal?: string; startDate?: string; endDate?: string }) =>
    p3Fetch<any>('/sprints', { method: 'POST', body: JSON.stringify(body) }),
  startSprint: (id: string) => p3Fetch(`/sprints/${id}/start`, { method: 'POST' }),
  completeSprint: (id: string, moveIncompleteToSprintId = '') =>
    p3Fetch<any>(`/sprints/${id}/complete`, { method: 'POST', body: JSON.stringify({ moveIncompleteToSprintId }) }),
  addSprintItem: (id: string, workItemId: string) =>
    p3Fetch(`/sprints/${id}/items`, { method: 'POST', body: JSON.stringify({ workItemId }) }),
  backlog: (projectId = '') => p3Fetch<any[]>(`/backlog${projectId ? `?projectId=${projectId}` : ''}`),
  updateBacklogRank: (workItemId: string, rank: number) =>
    p3Fetch(`/work-items/${workItemId}/backlog-rank`, { method: 'PATCH', body: JSON.stringify({ rank }) }),

  // Milestones
  milestones: (projectId = '') => p3Fetch<any[]>(`/milestones${projectId ? `?projectId=${projectId}` : ''}`),
  createMilestone: (body: { projectId: string; name: string; description?: string; targetDate?: string; completionCriteria?: string }) =>
    p3Fetch<any>('/milestones', { method: 'POST', body: JSON.stringify(body) }),
  updateMilestoneStatus: (id: string, status: string) =>
    p3Fetch(`/milestones/${id}`, { method: 'PATCH', body: JSON.stringify({ status }) }),

  // Custom Fields
  customFields: () => p3Fetch<any[]>('/custom-fields'),
  createCustomField: (body: { name: string; fieldKey?: string; fieldType: string; description?: string; formulaExpr?: string; isRequired?: boolean; options?: string[] }) =>
    p3Fetch<any>('/custom-fields', { method: 'POST', body: JSON.stringify(body) }),

  // Dependencies
  links: (workItemId: string) => p3Fetch<any[]>(`/work-items/${workItemId}/links`),
  createLink: (workItemId: string, targetId: string, linkType = 'blocks') =>
    p3Fetch<any>(`/work-items/${workItemId}/links`, { method: 'POST', body: JSON.stringify({ targetId, linkType }) }),
  deleteLink: (workItemId: string, linkId: string) =>
    p3Fetch(`/work-items/${workItemId}/links/${linkId}`, { method: 'DELETE' }),

  // Time Tracking & Timers
  workLogs: () => p3Fetch<any[]>('/work-logs'),
  createWorkLog: (body: { workItemId: string; durationMinutes: number; description?: string; workDate?: string }) =>
    p3Fetch<any>('/work-logs', { method: 'POST', body: JSON.stringify(body) }),
  activeTimer: () => p3Fetch<any | null>('/timers/active'),
  startTimer: (workItemId: string, description = '') =>
    p3Fetch<any>('/timers/start', { method: 'POST', body: JSON.stringify({ workItemId, description }) }),
  stopTimer: () => p3Fetch<any>('/timers/stop', { method: 'POST' }),

  // Saved Views
  savedViews: () => p3Fetch<any[]>('/saved-views'),
  createSavedView: (body: { name: string; viewType: string; visibility: string; description?: string }) =>
    p3Fetch<any>('/saved-views', { method: 'POST', body: JSON.stringify(body) }),
  deleteSavedView: (id: string) => p3Fetch(`/saved-views/${id}`, { method: 'DELETE' }),

  // Workflow Drafts
  workflowDrafts: () => p3Fetch<any[]>('/workflow-drafts'),
  saveWorkflowDraft: (body: { name: string; description?: string; nodes: any[]; edges: any[] }) =>
    p3Fetch<any>('/workflow-drafts', { method: 'POST', body: JSON.stringify(body) }),
  publishWorkflowDraft: (id: string) => p3Fetch(`/workflow-drafts/${id}/publish`, { method: 'POST' }),

  // Trash & Recovery
  trash: () => p3Fetch<any[]>('/trash'),
  trashWorkItem: (workItemId: string) => p3Fetch<any>(`/work-items/${workItemId}/trash`, { method: 'POST' }),
  restoreTrash: (trashId: string) => p3Fetch<any>(`/trash/${trashId}/restore`, { method: 'POST' }),

  // ===== WORK ITEM DETAILS API ENDPOINTS =====

  // Get work item details
  workItem: (workItemId: string) => p3Fetch<any>(`/work-items/${workItemId}`),

  // Update work item
  updateWorkItem: (workItemId: string, body: WorkItemFormData) =>
    p3Fetch<any>(`/work-items/${workItemId}`, { method: 'PATCH', body: JSON.stringify(body)}),

  // Add comment to work item
  addComment: (workItemId: string, commentText: string) =>
    p3Fetch<any>(`/work-items/${workItemId}/comments`, { method: 'POST', body: JSON.stringify({ text: commentText })}),

  // Get work item comments
  comments: (workItemId: string) => p3Fetch<any[]>(`/work-items/${workItemId}/comments`),

  // Update checklist items
  updateChecklist: (workItemId: string, checklistItems: ChecklistItem[]) =>
    p3Fetch<any>(`/work-items/${workItemId}/checklist`, { method: 'PATCH', body: JSON.stringify({ checklistItems })}),

  // Subtasks
  subtasks: (workItemId: string) => p3Fetch<any[]>(`/work-items/${workItemId}/subtasks`),
  createSubtask: (workItemId: string, body: { summary: string; status?: string }) =>
    p3Fetch<any>(`/work-items/${workItemId}/subtasks`, { method: 'POST', body: JSON.stringify(body)}),
  updateSubtask: (workItemId: string, subtaskId: string, body: { summary: string; status?: string }) =>
    p3Fetch<any>(`/work-items/${workItemId}/subtasks/${subtaskId}`, { method: 'PATCH', body: JSON.stringify(body)}),
  deleteSubtask: (workItemId: string, subtaskId: string) =>
    p3Fetch<any>(`/work-items/${workItemId}/subtasks/${subtaskId}`, { method: 'DELETE'}),

  // Dependencies
  dependencies: (workItemId: string) => p3Fetch<any[]>(`/work-items/${workItemId}/dependencies`),
  addDependency: (workItemId: string, body: { targetId: string; linkType: 'blocks' | 'is_blocked_by' | 'depends_on' | 'relates_to' }) =>
    p3Fetch<any>(`/work-items/${workItemId}/dependencies`, { method: 'POST', body: JSON.stringify(body)}),
  removeDependency: (workItemId: string, dependencyId: string) =>
    p3Fetch<any>(`/work-items/${workItemId}/dependencies/${dependencyId}`, { method: 'DELETE'}),

  // Watchers
  watchers: (workItemId: string) => p3Fetch<any[]>(`/work-items/${workItemId}/watchers`),
  addWatcher: (workItemId: string, userId: string) =>
    p3Fetch<any>(`/work-items/${workItemId}/watchers`, { method: 'POST', body: JSON.stringify({ userId })}),
  removeWatcher: (workItemId: string, userId: string) =>
    p3Fetch<any>(`/work-items/${workItemId}/watchers/${userId}`, { method: 'DELETE'}),

  // Reviewers
  reviewers: (workItemId: string) => p3Fetch<any[]>(`/work-items/${workItemId}/reviewers`),
  addReviewer: (workItemId: string, userId: string) =>
    p3Fetch<any>(`/work-items/${workItemId}/reviewers`, { method: 'POST', body: JSON.stringify({ userId })}),
  removeReviewer: (workItemId: string, userId: string) =>
    p3Fetch<any>(`/work-items/${workItemId}/reviewers/${userId}`, { method: 'DELETE'}),

  // Assignee
  assign: (workItemId: string, userId: string) =>
    p3Fetch<any>(`/work-items/${workItemId}/assign`, { method: 'POST', body: JSON.stringify({ userId })}),

  // Labels
  labels: (workItemId: string) => p3Fetch<any[]>(`/work-items/${workItemId}/labels`),
  addLabel: (workItemId: string, label: string) =>
    p3Fetch<any>(`/work-items/${workItemId}/labels`, { method: 'POST', body: JSON.stringify({ label })}),
  removeLabel: (workItemId: string, label: string) =>
    p3Fetch<any>(`/work-items/${workItemId}/labels/${label}`, { method: 'DELETE'}),

  // Custom Fields
  customFields: (workItemId: string) => p3Fetch<any[]>(`/work-items/${workItemId}/custom-fields`),
  updateCustomField: (workItemId: string, body: { fieldKey: string; value: any }) =>
    p3Fetch<any>(`/work-items/${workItemId}/custom-fields/${fieldKey}`, { method: 'PATCH', body: JSON.stringify(body)}),

  // Attachments
  attachments: (workItemId: string) => p3Fetch<any[]>(`/work-items/${workItemId}/attachments`),
  createAttachment: (workItemId: string, body: { name: string; type: string; content?: string; fileUrl?: string }) =>
    p3Fetch<any>(`/work-items/${workItemId}/attachments`, { method: 'POST', body: JSON.stringify(body)}),
  deleteAttachment: (workItemId: string, attachmentId: string) =>
    p3Fetch<any>(`/work-items/${workItemId}/attachments/${attachmentId}`, { method: 'DELETE'}),

  // Activity History
  activity: (workItemId: string) => p3Fetch<any[]>(`/work-items/${workItemId}/activity`),

  // Time Logging
  timeLogs: (workItemId: string) => p3Fetch<any[]>(`/work-items/${workItemId}/time-logs`),
  createTimeLog: (workItemId: string, body: { durationMinutes: number; description?: string; workDate?: string }) =>
    p3Fetch<any>(`/work-items/${workItemId}/time-logs`, { method: 'POST', body: JSON.stringify(body)}),

  // Estimated/Remaining time
  estimate: (workItemId: string, body: { estimatedMinutes: number; remainingMinutes: number }) =>
    p3Fetch<any>(`/work-items/${workItemId}/estimate`, { method: 'PATCH', body: JSON.stringify(body)}),

  // Labels list (project-level)
  labelList: () => p3Fetch<any[]>('/labels'),

  // Epics/Stories
  epics: (projectId = '') => p3Fetch<any[]>(`/epics${projectId ? `?projectId=${projectId}` : ''}`),
  createEpic: (body: { name: string; description?: string; projectId: string; targetDate?: string }) =>
    p3Fetch<any>('/epics', { method: 'POST', body: JSON.stringify(body)}),
  updateEpic: (id: string, body: { name?: string; description?: string; targetDate?: string; status?: string }) =>
    p3Fetch<any>(`/epics/${id}`, { method: 'PATCH', body: JSON.stringify(body)}),

  // Watchers list (project-level)
  watcherList: () => p3Fetch<any[]>('/users'),

  // Work Item Custom Field Values
  listWorkItemCustomFields: (workItemId: string) => p3Fetch<CustomFieldValue[]>(`/work-items/${workItemId}/custom-fields`),
  upsertWorkItemCustomField: (workItemId: string, body: { fieldKey: string; fieldType: string; stringValue?: number; numberValue?: boolean; booleanValue?: string; jsonValue?: any }) =>
    p3Fetch<any>(`/work-items/${workItemId}/custom-fields`, { method: 'PATCH', body: JSON.stringify(body)}),
  removeWorkItemCustomField: (workItemId: string, fieldKey: string) => p3Fetch<any>(`/work-items/${workItemId}/custom-fields/${fieldKey}`, { method: 'DELETE'}),
};
