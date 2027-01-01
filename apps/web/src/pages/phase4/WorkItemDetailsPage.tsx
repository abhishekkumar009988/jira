import { useEffect, useState } from 'react';
import { 
  ArrowDown, ArrowUp, Bookmark, Calendar, CheckSquare, Clock, 
  Folder, Flag, Info, Link, List, Mail, MapPin, 
  MessageCircle, Moon, Mouse, Notifications, 
  PlayCircle, Profile, Refresh, Repeat, 
  Search, Settings, Share, Star, ThumbsUp, 
  Trash2, User, Users, 
} from 'lucide-react';
import { ReactFlow, Background, Controls, type Edge, type Node } from '@xyflow/react';
import '@xyflow/react/dist/style.css';
import { Alert, Badge, Button, Card, Divider, Input, Select, Slider, Textarea } from '@/components/ui';
import { apiClient } from '@/configuration/env';
import { phase4Api } from '@/services/phase4Api';
import TipTapEditor from '@/components/tiptap/TipTapEditor';
import { useToast } from '@/hooks/use-toast';

interface WorkItemFormData {
  id?: string;
  itemKey?: string;
  summary?: string;
  description?: string;
  acceptanceCriteria?: string;
  statusId?: string;
  workTypeId?: string;
  priority?: string;
  dueDate?: string | null;
  startDate?: string | null;
  estimatedMinutes?: number | null;
  remainingMinutes?: number | null;
  assigneeId?: string | null;
  teamId?: string | null;
  epicId?: string | null;
  labels?: string[];
  customFields?: Record<string, any>;
  checklistItems?: ChecklistItem[];
  subtasks?: Subtask[];
  dependencies?: Dependency[];
  watchers?: string[];
  reviewers?: string[];
  attachedFiles?: AttachedFile[];
}

interface ChecklistItem {
  id: string;
  text: string;
  completed: boolean;
}

interface Subtask {
  id: string;
  summary: string;
  status: string;
}

interface Dependency {
  id: string;
  key: string;
  type: 'blocks' | 'is_blocked_by' | 'depends_on' | 'relates_to';
}

interface AttachedFile {
  id: string;
  name: string;
  size: number;
  url: string;
  type: string;
}

export function WorkItemDetailsPage({ routeParams }: { routeParams: { id: string } }) {
  const [form, setForm] = useState<WorkItemFormData>({});
  const [statuses, setStatuses] = useState<string[]>([]);
  const [workTypes, setWorkTypes] = useState<string[]>([]);
  const [assignees, setAssignees] = useState<string[]>([]);
  const [teams, setTeams] = useState<string[]>([]);
  const [epics, setEpics] = useState<string[]>([]);
  const [labels, setLabels] = useState<string[]>([]);
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');
  const [loading, setLoading] = useState(false);
  const [showChecklist, setShowChecklist] = useState(false);
  const [showSubtasks, setShowSubtasks] = useState(false);
  const [showDependencies, setShowDependencies] = useState(false);
  const [showComments, setShowComments] = useState(false);
  const [commentText, setCommentText] = useState('');

  const loadData = async () => {
    setLoading(true);
    try {
      // Load work item data
      const wi = await phase4Api.workItem(form.id || '').catch(() => null);
      if (wi) {
        setForm({
          ...form,
          id: wi.id,
          itemKey: wi.itemKey,
          summary: wi.summary,
          description: wi.description,
          acceptanceCriteria: wi.acceptanceCriteria,
          statusId: wi.statusId,
          workTypeId: wi.workTypeId,
          priority: wi.priority,
          dueDate: wi.dueDate,
          startDate: wi.startDate,
          estimatedMinutes: wi.estimatedMinutes,
          remainingMinutes: wi.remainingMinutes,
          assigneeId: wi.assigneeId,
          teamId: wi.teamId,
          epicId: wi.epicId,
          labels: wi.labels || [],
          customFields: wi.customFields || {},
          checklistItems: wi.checklistItems || [],
          subtasks: wi.subtasks || [],
          dependencies: wi.dependencies || [],
          watchers: wi.watchers || [],
          reviewers: wi.reviewers || [],
          attachedFiles: wi.attachedFiles || [],
        });
      }

      // Load reference data
      const [statusRes, workTypeRes, assigneeRes, teamRes, epicRes, labelRes] = await Promise.all([
        phase4Api.statuses().catch(() => [] as any[]),
        phase4Api.workTypes().catch(() => [] as any[]),
        phase4Api.assignees().catch(() => [] as any[]),
        phase4Api.teams().catch(() => [] as any[]),
        phase4Api.epics().catch(() => [] as any[]),
        phase4Api.labels().catch(() => [] as any[]),
      ]);
      
      setStatuses(statusRes.map((s: any) => s.id || s.name));
      setWorkTypes(workTypeRes.map((w: any) => w.id || w.name));
      setAssignees(assigneeRes.map((a: any) => a.id || a.name || a.email));
      setTeams(teamRes.map((t: any) => t.id || t.name));
      setEpics(epicRes.map((e: any) => e.id || e.key));
      setLabels(labelRes.map((l: any) => l.id || l.name));
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to load work item');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void loadData();
  }, []);

  const save = async () => {
    setErr('');
    setMsg('');
    setLoading(true);
    try {
      await phase4Api.updateWorkItem({
        id: form.id!,
        itemKey: form.itemKey!,
        summary: form.summary!,
        description: form.description!,
        acceptanceCriteria: form.acceptanceCriteria,
        statusId: form.statusId,
        workTypeId: form.workTypeId,
        priority: form.priority,
        dueDate: form.dueDate,
        startDate: form.startDate,
        estimatedMinutes: form.estimatedMinutes,
        remainingMinutes: form.remainingMinutes,
        assigneeId: form.assigneeId,
        teamId: form.teamId,
        epicId: form.epicId,
        labels: form.labels,
        customFields: form.customFields,
        checklistItems: form.checklistItems,
        subtasks: form.subtasks,
        dependencies: form.dependencies,
        watchers: form.watchers,
        reviewers: form.reviewers,
        attachedFiles: form.attachedFiles,
      }).catch(() => {});
      setMsg('Work item updated successfully.');
      void loadData();
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to save work item');
    } finally {
      setLoading(false);
    }
  };

  const addComment = async () => {
    if (!commentText.trim()) return;
    setErr('');
    setLoading(true);
    try {
      await phase4Api.addComment(form.id!, commentText).catch(() => {});
      setCommentText('');
      void loadData();
      setMsg('Comment added.');
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to add comment');
    } finally {
      setLoading(false);
    }
  };

  const toggleChecklistItem = (id: string) => {
    setForm(prev => ({
      ...prev,
      checklistItems: prev.checklistItems.map(item =>
        item.id === id ? { ...item, completed: !item.completed } : item
      ),
    }));
  };

  const addSubtask = () => {
    setForm(prev => ({
      ...prev,
      subtasks: [...(prev.subtasks || []), { id: Date.now().toString(), summary: '', status: 'todo' }],
    }));
  };

  const removeSubtask = (id: string) => {
    setForm(prev => ({
      ...prev,
      subtasks: prev.subtasks?.filter(s => s.id !== id) || [],
    }));
  };

  const addDependency = () => {
    setForm(prev => ({
      ...prev,
      dependencies: [...(prev.dependencies || []), { id: Date.now().toString(), key: '', type: 'blocks' }],
    }));
  };

  const removeDependency = (id: string) => {
    setForm(prev => ({
      ...prev,
      dependencies: prev.dependencies?.filter(d => d.id !== id) || [],
    }));
  };

  if (loading) {
    return (
      <div className="flex flex-col items-center justify-center min-h-[500px]">
        <span className="animate-spin rounded-full h-8 w-8 border-b-current text-primary" />
      </div>
    );
  }

  return (
    <div className="md:ml-64">
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg">
            <List className="h-5 w-5 text-primary" /> Work Item Details
          </h1>
          <Button size="sm" variant="secondary" onClick={() => window.history.back()}>
            Back to Board
          </Button>
        </div>

        {err ? (
          <Alert tone="critical" title="Error">{err}</Alert>
        ) : null}

        <Card className="p-6">
          <form className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            
            {/* Basic Info */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Basic Information</h2>
              <Divider />
              
              <Input
                placeholder="Summary *"
                value={form.itemKey || ''}
                onChange={(e) => setForm(prev => ({ ...prev, itemKey: e.target.value }))}
                readOnly
                className="border-b-0"
              />
              
              <Input
                placeholder="Work Item ID"
                value={form.id || ''}
                onChange={(e) => setForm(prev => ({ ...prev, id: e.target.value }))}
                readOnly
                className="border-b-0"
              />
              
              <Textarea
                placeholder="Summary description..."
                value={form.summary || ''}
                onChange={(e) => setForm(prev => ({ ...prev, summary: e.target.value }))}
                rows={3}
                resize="vertical"
                className="h-24"
              />
              
              <Textarea
                placeholder="Description"
                value={form.description || ''}
                onChange={(e) => setForm(prev => ({ ...prev, description: e.target.value }))}
                rows={5}
                resize="vertical"
                className="h-40"
              >
                {form.description && (
                  <TipTapEditor initialContent={form.description} onChange={(content: string) => 
                    setForm(prev => ({ ...prev, description: content }))} />
                )}
              </Textarea>
              
              <Select
                placeholder="Status"
                value={form.statusId || ''}
                onChange={(e) => setForm(prev => ({ ...prev, statusId: e.target.value }))}
                className="h-10"
              >
                {statuses.map((s: any) => (
                  <Select.Item key={s} value={s}>
                    {s}
                  </Select.Item>
                ))}
              </Select>
              
              <Select
                placeholder="Work Type"
                value={form.workTypeId || ''}
                onChange={(e) => setForm(prev => ({ ...prev, workTypeId: e.target.value }))}
                className="h-10"
              >
                {workTypes.map((w: any) => (
                  <Select.Item key={w} value={w}>
                    {w}
                  </Select.Item>
                ))}
              </Select>
              
              <Select
                placeholder="Priority"
                value={form.priority || ''}
                onChange={(e) => setForm(prev => ({ ...prev, priority: e.target.value }))}
                className="h-10"
              >
                <Select.Item value="critical">Critical</Select.Item>
                <Select.Item value="high">High</Select.Item>
                <Select.Item value="medium">Medium</Select.Item>
                <Select.Item value="low">Low</Select.Item>
              </Select>
              
              <div className="grid grid-cols-2 gap-2">
                <Input
                  type="date"
                  placeholder="Due Date"
                  value={form.dueDate || ''}
                  onChange={(e) => setForm(prev => ({ ...prev, dueDate: e.target.value || undefined }))}
                />
                <Input
                  type="date"
                  placeholder="Start Date"
                  value={form.startDate || ''}
                  onChange={(e) => setForm(prev => ({ ...prev, startDate: e.target.value || undefined }))}
                />
              </div>
              
              <div className="grid grid-cols-2 gap-2">
                <Input
                  placeholder="Est. Minutes"
                  type="number"
                  value={form.estimatedMinutes !== undefined ? String(form.estimatedMinutes) : ''}
                  onChange={(e) => setForm(prev => ({ ...prev, estimatedMinutes: e.target.valueAsNumber || undefined }))}
                />
                <Input
                  placeholder="Rem. Minutes"
                  type="number"
                  value={form.remainingMinutes !== undefined ? String(form.remainingMinutes) : ''}
                  onChange={(e) => setForm(prev => ({ ...prev, remainingMinutes: e.target.valueAsNumber }))}
                />
              </div>
            </div>

            {/* Assignment */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Assignment</h2>
              <Divider />
              
              <Select
                placeholder="Assignee"
                value={form.assigneeId || ''}
                onChange={(e) => setForm(prev => ({ ...prev, assigneeId: e.target.value }))}
                className="h-10"
              >
                {assignees.map((a: any) => (
                  <Select.Item key={a} value={a}>
                    {a}
                  </Select.Item>
                ))}
              </Select>
              
              <Select
                placeholder="Team"
                value={form.teamId || ''}
                onChange={(e) => setForm(prev => ({ ...prev, teamId: e.target.value }))}
                className="h-10"
              >
                {teams.map((t: any) => (
                  <Select.Item key={t} value={t}>
                    {t}
                  </Select.Item>
                ))}
              </Select>
              
              <Select
                placeholder="Epic/Story"
                value={form.epicId || ''}
                onChange={(e) => setForm(prev => ({ ...prev, epicId: e.target.value }))}
                className="h-10"
              >
                {epics.map((e: any) => (
                  <Select.Item key={e} value={e}>
                    {e}
                  </Select.Item>
                ))}
              </Select>
            </div>

            {/* Labels & Custom Fields */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Labels &amp; Custom Fields</h2>
              <Divider />
              
              <Select
                multiple
                placeholder="Labels"
                value={form.labels || []}
                onChange={(selected: any) => setForm(prev => ({ ...prev, labels: selected.map((v: string) => v?.toString() || '') }))}
                className="h-20"
              >
                {labels.map((l: any) => (
                  <Select.Item key={l} value={l}>
                    {l}
                  </Select.Item>
                ))
              </Select>
            </div>

            {/* Custom Fields */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Custom Fields</h2>
              <Divider />
              {Object.entries(form.customFields || {}).length > 0 && (
                <Card className="p-4 mt-4">
                  <h3 className="text-sm font-medium text-fg mb-3">Custom Fields</h3>
                  <div className="space-y-2">
                    {Object.entries(form.customFields || {}).map(([fieldKey, fieldValue]) => (
                      <div key={fieldKey} className="flex items-center gap-2 p-2 border rounded bg-surface">
                        <span className="text-sm font-medium text-fg capitalize capitalize">{fieldKey}</span>
                        <span className="text-xs text-fg-muted capitalize capitalize ml-2">{typeof fieldValue === 'string' ? fieldValue : JSON.stringify(fieldValue)}</span>
                      </div>
                    ))}
                  </div>
                </Card>
              )}
            </div>

            {/* Checklists */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Checklists</h2>
              <Divider />
              <Button 
                size="sm" 
                variant="outline" 
                onClick={() => setShowChecklist(true)}
                className="mb-2"
              >
                Add Checklist Item
              </Button>
              {showChecklist && (
                <Card className="p-4">
                  <Input
                    placeholder="Checklist item..."
                    value={commentText}
                    onChange={(e) => setCommentText(e.target.value)}
                    className="w-full mb-2"
                  />
                  <div className="flex gap-2">
                    <Button size="sm" onClick={() => {
                      setForm(prev => ({
                        ...prev,
                        checklistItems: [...(prev.checklistItems || []), { id: Date.now().toString(), text: commentText, completed: false }],
                      }));
                      setCommentText('');
                      setShowChecklist(false);
                    }}>
                      Add
                    </Button>
                    <Button size="sm" variant="secondary" onClick={() => setShowChecklist(false)}>
                      Cancel
                    </Button>
                  </div>
                  <Divider />
                  {form.checklistItems?.map((item: ChecklistItem) => (
                    <div key={item.id} className="flex items-center gap-2">
                      <input
                        type="checkbox"
                        checked={item.completed}
                        onChange={() => toggleChecklistItem(item.id)}
                        className="h-4 w-4"
                      />
                      <span className={item.completed ? 'line-through text-fg-muted' : 'text-fg'}>
                        {item.text}
                      </span>
                      <Button 
                        size="icon" 
                        variant="ghost" 
                        className="text-fg-muted"
                        onClick={() => removeChecklistItem(item.id)}
                      >
                        <Trash2 className="h-3 w-3" />
                      </Button>
                    </div>
                  ))}
                </Card>
              )}
            </div>

            {/* Subtasks */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Nested Subtasks</h2>
              <Divider />
              <Button 
                size="sm" 
                variant="outline" 
                onClick={() => setShowSubtasks(true)}
                className="mb-2"
              >
                Add Subtask
              </Button>
              {showSubtasks && (
                <Card className="p-4">
                  <Input
                    placeholder="Subtask summary..."
                    value={commentText}
                    onChange={(e) => setCommentText(e.target.value)}
                    className="w-full mb-2"
                  />
                  <div className="flex gap-2">
                    <Button size="sm" onClick={() => {
                      addSubtask();
                      setCommentText('');
                      setShowSubtasks(false);
                    }}>
                      Add
                    </Button>
                    <Button size="sm" variant="secondary" onClick={() => setShowSubtasks(false)}>
                      Cancel
                    </Button>
                  </div>
                  <Divider />
                  {form.subtasks?.map((sub: Subtask) => (
                    <div key={sub.id} className="flex items-center gap-2 p-2 border rounded bg-surface">
                      <input
                        type="text"
                        value={sub.summary}
                        onChange={(e) => setForm(prev => ({
                          ...prev,
                          subtasks: prev.subtasks!.map(s => s.id === sub.id ? { ...s, summary: e.target.value } : s),
                        }))}
                        className="flex-1 border-none focus:none"
                      />
                      <span className="text-xs text-fg-muted capitalize">{sub.status}</span>
                      <Button 
                        size="icon" 
                        variant="ghost" 
                        className="text-fg-muted"
                        onClick={() => removeSubtask(sub.id)}
                      >
                        <Trash2 className="h-3 w-3" />
                      </Button>
                    </div>
                  ))}
                </Card>
              )}
            </div>

            {/* Dependencies */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Dependencies</h2>
              <Divider />
              <Button 
                size="sm" 
                variant="outline" 
                onClick={() => setShowDependencies(true)}
                className="mb-2"
              >
                Add Dependency
              </Button>
              {showDependencies && (
                <Card className="p-4">
                  <Select
                    placeholder="Linked Work Item..."
                    value={commentText}
                    onChange={(e) => setCommentText(e.target.value)}
                    className="w-full mb-2"
                  >
                    {/* Would load available work items */}
                  </Select>
                  <select className="w-full mb-2 border border-border-input bg-[var(--bg-input)] rounded-md px-3 text-sm text-fg">
                    <option value="blocks">Blocks</option>
                    <option value="is_blocked_by">Is Blocked By</option>
                    <option value="depends_on">Depends On</option>
                    <option value="relates_to">Relates To</option>
                  </select>
                  <div className="flex gap-2">
                    <Button size="sm" onClick={() => {
                      addDependency();
                      setCommentText('');
                      setShowDependencies(false);
                    }}>
                      Add
                    </Button>
                    <Button size="sm" variant="secondary" onClick={() => setShowDependencies(false)}>
                      Cancel
                    </Button>
                  </div>
                  <Divider />
                  {form.dependencies?.map((dep: Dependency) => (
                    <div key={dep.id} className="flex items-center gap-2 p-2 border rounded bg-surface">
                      <span className="text-sm text-fg capitalize capitalize">{dep.key || '—'}</span>
                      <span className="text-xs text-fg-muted capitalize capitalize">{dep.type}</span>
                      <Button 
                        size="icon" 
                        variant="ghost" 
                        className="text-fg-muted"
                        onClick={() => removeDependency(dep.id)}
                      >
                        <Trash2 className="h-3 w-3" />
                      </Button>
                    </div>
                  ))}
                </Card>
              )}
            </div>

            {/* Comments */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Comments &amp; Activity</h2>
              <Divider />
              {showComments && (
                <Card className="p-4">
                  <Input
                    placeholder="Add a comment..."
                    value={commentText}
                    onChange={(e) => setCommentText(e.target.value)}
                    className="w-full mb-2"
                  />
                  <div className="flex gap-2">
                    <Button size="sm" onClick={() => {
                      addComment();
                      setCommentText('');
                      setShowComments(false);
                    }}>
                      Post
                    </Button>
                    <Button size="sm" variant="secondary" onClick={() => setShowComments(false)}>
                      Cancel
                    </Button>
                  </div>
                  <Divider />
                  {/* Comments list would go here */}
                </Card>
              )}
              
              {/* Quick comment input always visible at bottom */}
              <Card className="p-4 border-t">
                <Input
                  placeholder="Add a comment or work log..."
                  value={commentText}
                  onChange={(e) => setCommentText(e.target.value)}
                  className="w-full mb-2"
                  rows={1}
                />
                <div className="flex gap-2">
                  <Button size="sm" onClick={() => addComment()}>
                    Send
                  </Button>
                  <Button size="sm" variant="secondary" onClick={() => setCommentText('')}>
                    Cancel
                  </Button>
                </div>
              </Card>
            </div>

            {/* Time Logging */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Time Logging</h2>
              <Divider />
              <div className="grid grid-cols-2 gap-2">
                <Input
                  placeholder="Logged minutes"
                  type="number"
                  value={form.estimatedMinutes !== undefined ? String(form.estimatedMinutes) : ''}
                  onChange={(e) => setForm(prev => ({ ...prev, estimatedMinutes: e.target.valueAsNumber }))}
                />
                <Input
                  placeholder="Remaining minutes"
                  type="number"
                  value={form.remainingMinutes !== undefined ? String(form.remainingMinutes) : ''}
                  onChange={(e) => setForm(prev => ({ ...prev, remainingMinutes: e.target.valueAsNumber }))}
                />
              </div>
              <Select
                placeholder="Time spent category"
                value={form.statusId || ''}
                onChange={(e) => setForm(prev => ({ ...prev, statusId: e.target.value }))}
                className="h-10"
              >
                <Select.Item value="dev">Development</Select.Item>
                <Select.Item value="test">Testing</Select.Item>
                <Select.Item value="review">Code Review</Select.Item>
                <Select.Item value="doc">Documentation</Select.Item>
              </Select>
            </div>

            {/* Actions */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Actions</h2>
              <Divider />
              <div className="grid grid-cols-2 gap-2">
                <Button 
                  size="sm" 
                  variant="outline" 
                  onClick={() => window.location.href = `/projects/${form.projectId || ''}/work-items/${form.id}/clone`}
                >
                  Clone
                </Button>
                <Button 
                  size="sm" 
                  variant="outline" 
                  onClick={() => window.location.href = `/projects/${form.projectId || ''}/work-items/${form.id}/convert`}
                >
                  Convert Type
                </Button>
              </div>
              <div className="grid grid-cols-3 gap-2">
                <Button 
                  size="sm" 
                  variant="outline" 
                  onClick={() => window.location.href = `/projects/${form.projectId || ''}/work-items/${form.id}/move`}
                >
                  Move Project
                </Button>
                <Button 
                  size="sm" 
                  variant="outline" 
                  onClick={() => setForm(prev => ({ ...prev, priority: 'high' }))}
                >
                  Set Priority → High
                </Button>
                <Button 
                  size="sm" 
                  variant="outline" 
                  onClick={() => setForm(prev => ({ ...prev, statusId: 'In Progress' }))}
                >
                  Set Status → In Progress
                </Button>
              </div>
              <Button 
                size="sm" 
                variant="destructive" 
                onClick={() => {
                  if (window.confirm('Archive this work item?')) {
                    // Archive action
                  }
                }}
              >
                Archive
              </Button>
              <Button 
                size="sm" 
                variant="destructive" 
              >
                Trash
              </Button>
            </div>

          </form>
        </Card>
      </div>
    </div>
  );
}