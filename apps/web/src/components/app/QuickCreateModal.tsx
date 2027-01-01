import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { z } from 'zod';
import { ApiClientError } from '@projectos/api-client';
import { apiClient } from '@/configuration/env';
import { useToast } from '@/providers/ToastProvider';
import { useUIStore } from '@/stores/uiStore';
import { Button, FieldError, Input, Label, Modal, Select, Tabs, Textarea } from '@/components/ui';

const projectSchema = z.object({
  key: z.string().regex(/^[A-Za-z][A-Za-z0-9]{1,9}$/, '2–10 alphanumeric chars starting with a letter'),
  name: z.string().min(2, 'Name is required (min 2 chars)').max(160),
  description: z.string().max(1000).optional(),
  template: z.enum(['software_development', 'kanban', 'scrum', 'bug_tracking', 'customer_support', 'business_operations', 'blank']),
  priority: z.enum(['low', 'medium', 'high', 'critical']),
  visibility: z.enum(['private', 'internal', 'client_visible']),
  category: z.string().min(2).max(80),
});

const workItemSchema = z.object({
  projectId: z.string().min(1, 'Please select a project'),
  workTypeKey: z.string().min(1),
  summary: z.string().min(2, 'Summary is required').max(240),
  description: z.string().max(4000).optional(),
  priority: z.enum(['low', 'medium', 'high', 'critical']),
  severity: z.enum(['minor', 'major', 'critical', 'blocker']),
  storyPoints: z.string().optional(),
});

export function QuickCreateModal() {
  const qc = useQueryClient();
  const { push } = useToast();
  const { quickCreateOpen, setQuickCreateOpen, setSelectedWorkItemId } = useUIStore();
  const [tab, setTab] = useState<'task' | 'project'>('task');
  const [errors, setErrors] = useState<Record<string, string>>({});

  const { data: projectsRes } = useQuery({
    queryKey: ['projects', 'dropdown'],
    queryFn: ({ signal }) => apiClient.listProjects({ pageSize: 50 }, { signal }),
    enabled: quickCreateOpen,
  });

  const [wi, setWi] = useState({
    projectId: '',
    workTypeKey: 'task',
    summary: '',
    description: '',
    priority: 'medium' as 'low' | 'medium' | 'high' | 'critical',
    severity: 'major' as 'minor' | 'major' | 'critical' | 'blocker',
    storyPoints: '',
  });

  const [proj, setProj] = useState({
    key: '',
    name: '',
    description: '',
    template: 'kanban' as z.infer<typeof projectSchema>['template'],
    priority: 'medium' as z.infer<typeof projectSchema>['priority'],
    visibility: 'internal' as z.infer<typeof projectSchema>['visibility'],
    category: 'Software Engineering',
  });

  const projects = projectsRes?.data ?? [];
  const effectiveProjectId = wi.projectId || projects[0]?.id || '';

  const createWi = useMutation({
    mutationFn: () =>
      apiClient.createWorkItem({
        projectId: effectiveProjectId,
        workTypeKey: wi.workTypeKey,
        summary: wi.summary,
        description: wi.description,
        priority: wi.priority,
        severity: wi.severity,
        storyPoints: wi.storyPoints ? Number(wi.storyPoints) : null,
      }),
    onSuccess: (res) => {
      push(`Created ${res.data.key}`, { description: res.data.summary, tone: 'success' });
      void qc.invalidateQueries({ queryKey: ['work-items'] });
      void qc.invalidateQueries({ queryKey: ['boards'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
      void qc.invalidateQueries({ queryKey: ['projects'] });
      setWi({ projectId: '', workTypeKey: 'task', summary: '', description: '', priority: 'medium', severity: 'major', storyPoints: '' });
      setErrors({});
      setQuickCreateOpen(false);
      setSelectedWorkItemId(res.data.id);
    },
    onError: (err) => {
      if (err instanceof ApiClientError && err.fields) setErrors(err.fields);
      push('Could not create work item', { description: err instanceof Error ? err.message : 'Error', tone: 'critical' });
    },
  });

  const createProj = useMutation({
    mutationFn: () =>
      apiClient.createProject({
        key: proj.key.toUpperCase(),
        name: proj.name,
        description: proj.description,
        template: proj.template,
        priority: proj.priority,
        visibility: proj.visibility,
        category: proj.category,
      }),
    onSuccess: (res) => {
      push(`Created project ${res.data.key}`, { description: res.data.name, tone: 'success' });
      void qc.invalidateQueries({ queryKey: ['projects'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
      setProj({ key: '', name: '', description: '', template: 'kanban', priority: 'medium', visibility: 'internal', category: 'Software Engineering' });
      setErrors({});
      setQuickCreateOpen(false);
    },
    onError: (err) => {
      if (err instanceof ApiClientError && err.fields) setErrors(err.fields);
      push('Could not create project', { description: err instanceof Error ? err.message : 'Error', tone: 'critical' });
    },
  });

  const submitTask = () => {
    const parsed = workItemSchema.safeParse({ ...wi, projectId: effectiveProjectId });
    if (!parsed.success) {
      const next: Record<string, string> = {};
      for (const issue of parsed.error.issues) {
        if (issue.path[0]) next[String(issue.path[0])] = issue.message;
      }
      setErrors(next);
      return;
    }
    setErrors({});
    createWi.mutate();
  };

  const submitProject = () => {
    const parsed = projectSchema.safeParse(proj);
    if (!parsed.success) {
      const next: Record<string, string> = {};
      for (const issue of parsed.error.issues) {
        if (issue.path[0]) next[String(issue.path[0])] = issue.message;
      }
      setErrors(next);
      return;
    }
    setErrors({});
    createProj.mutate();
  };

  return (
    <Modal
      open={quickCreateOpen}
      onClose={() => setQuickCreateOpen(false)}
      title="Quick Create"
      description="Persist directly to the PostgreSQL development workspace."
      footer={
        <>
          <Button variant="outline" onClick={() => setQuickCreateOpen(false)}>
            Cancel
          </Button>
          {tab === 'task' ? (
            <Button loading={createWi.isPending} onClick={submitTask}>
              Create work item
            </Button>
          ) : (
            <Button loading={createProj.isPending} onClick={submitProject}>
              Create project
            </Button>
          )}
        </>
      }
    >
      <div className="mb-4">
        <Tabs
          tabs={[
            { id: 'task', label: 'Work Item' },
            { id: 'project', label: 'Project' },
          ]}
          active={tab}
          onChange={(id) => {
            setErrors({});
            setTab(id as 'task' | 'project');
          }}
        />
      </div>

      {tab === 'task' ? (
        <div className="space-y-4">
          <div className="grid gap-4 sm:grid-cols-2">
            <div>
              <Label htmlFor="qc-proj">Project</Label>
              <Select
                id="qc-proj"
                value={effectiveProjectId}
                onChange={(e) => setWi({ ...wi, projectId: e.target.value })}
                error={errors.projectId}
              >
                {projects.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.key} — {p.name}
                  </option>
                ))}
              </Select>
              <FieldError message={errors.projectId} />
            </div>
            <div>
              <Label htmlFor="qc-type">Work Type</Label>
              <Select id="qc-type" value={wi.workTypeKey} onChange={(e) => setWi({ ...wi, workTypeKey: e.target.value })}>
                <option value="task">Task</option>
                <option value="bug">Bug</option>
                <option value="story">Story</option>
                <option value="epic">Epic</option>
                <option value="improvement">Improvement</option>
                <option value="spike">Spike</option>
                <option value="incident">Incident</option>
              </Select>
            </div>
          </div>

          <div>
            <Label htmlFor="qc-summary">Summary</Label>
            <Input
              id="qc-summary"
              placeholder="e.g. Fix synthetic PDF table overflow on A4"
              value={wi.summary}
              onChange={(e) => setWi({ ...wi, summary: e.target.value })}
              error={errors.summary}
            />
            <FieldError message={errors.summary} />
          </div>

          <div>
            <Label htmlFor="qc-desc">Description</Label>
            <Textarea id="qc-desc" value={wi.description} onChange={(e) => setWi({ ...wi, description: e.target.value })} />
          </div>

          <div className="grid gap-4 sm:grid-cols-3">
            <div>
              <Label htmlFor="qc-prio">Priority</Label>
              <Select id="qc-prio" value={wi.priority} onChange={(e) => setWi({ ...wi, priority: e.target.value as typeof wi.priority })}>
                <option value="low">Low</option>
                <option value="medium">Medium</option>
                <option value="high">High</option>
                <option value="critical">Critical</option>
              </Select>
            </div>
            <div>
              <Label htmlFor="qc-sev">Severity</Label>
              <Select id="qc-sev" value={wi.severity} onChange={(e) => setWi({ ...wi, severity: e.target.value as typeof wi.severity })}>
                <option value="minor">Minor</option>
                <option value="major">Major</option>
                <option value="critical">Critical</option>
                <option value="blocker">Blocker</option>
              </Select>
            </div>
            <div>
              <Label htmlFor="qc-pts">Story Points</Label>
              <Input
                id="qc-pts"
                type="number"
                min="0"
                step="0.5"
                placeholder="e.g. 3"
                value={wi.storyPoints}
                onChange={(e) => setWi({ ...wi, storyPoints: e.target.value })}
              />
            </div>
          </div>
        </div>
      ) : (
        <div className="space-y-4">
          <div className="grid gap-4 sm:grid-cols-3">
            <div>
              <Label htmlFor="qp-key">Project Key</Label>
              <Input
                id="qp-key"
                placeholder="e.g. OPS"
                value={proj.key}
                onChange={(e) => setProj({ ...proj, key: e.target.value.toUpperCase() })}
                error={errors.key}
              />
              <FieldError message={errors.key} />
            </div>
            <div className="sm:col-span-2">
              <Label htmlFor="qp-name">Project Name</Label>
              <Input
                id="qp-name"
                placeholder="e.g. Operations Automation"
                value={proj.name}
                onChange={(e) => setProj({ ...proj, name: e.target.value })}
                error={errors.name}
              />
              <FieldError message={errors.name} />
            </div>
          </div>

          <div>
            <Label htmlFor="qp-desc">Description</Label>
            <Textarea id="qp-desc" value={proj.description} onChange={(e) => setProj({ ...proj, description: e.target.value })} />
          </div>

          <div className="grid gap-4 sm:grid-cols-3">
            <div>
              <Label htmlFor="qp-template">Template</Label>
              <Select
                id="qp-template"
                value={proj.template}
                onChange={(e) => setProj({ ...proj, template: e.target.value as typeof proj.template })}
              >
                <option value="software_development">Software Development</option>
                <option value="kanban">Kanban</option>
                <option value="scrum">Scrum</option>
                <option value="bug_tracking">Bug Tracking</option>
                <option value="customer_support">Customer Support</option>
                <option value="business_operations">Business Operations</option>
                <option value="blank">Blank Project</option>
              </Select>
            </div>
            <div>
              <Label htmlFor="qp-prio">Priority</Label>
              <Select id="qp-prio" value={proj.priority} onChange={(e) => setProj({ ...proj, priority: e.target.value as typeof proj.priority })}>
                <option value="low">Low</option>
                <option value="medium">Medium</option>
                <option value="high">High</option>
                <option value="critical">Critical</option>
              </Select>
            </div>
            <div>
              <Label htmlFor="qp-vis">Visibility</Label>
              <Select id="qp-vis" value={proj.visibility} onChange={(e) => setProj({ ...proj, visibility: e.target.value as typeof proj.visibility })}>
                <option value="internal">Internal</option>
                <option value="private">Private</option>
                <option value="client_visible">Client Visible</option>
              </Select>
            </div>
          </div>
        </div>
      )}
    </Modal>
  );
}
