import React, { useEffect, useState } from 'react';
import { 
  ArrowDown, ArrowUp, Bookmark, Calendar, CheckSquare, 
  Clock, Folder, Flag, Info, Link, 
  List, Mail, MessageCircle, 
  Notifications, PlayCircle, 
  Profile, Refresh, Repeat, 
  Search, Settings, Share, 
  Shield, Trash2, X, 
} from 'lucide-react';
import { Alert, Badge, Button, Card, Divider, Input, Select, Slider } from '@/components/ui';
import { useStore } from '@/stores/project-store';
import { phase4Api } from '@/services/phase4Api';
import { useToast } from '@/hooks/use-toast';
import { useParams } from 'react-router-dom';

interface WorkflowNode {
  id: string;
  label: string;
  category: 'start' | 'in_progress' | 'done' | 'cancel';
}

interface WorkflowEdge {
  id: string;
  source: string;
  target: string;
  label?: string;
}

interface WorkflowDraft {
  id?: string;
  name: string;
  description?: string;
  nodes: WorkflowNode[];
  edges: WorkflowEdge[];
}

interface WorkflowApprovalRule {
  id: string;
  name: string;
  description?: string;
  conditions: {
    status: string[];
    priority?: string[];
    assignee?: string[];
    labels?: string[];
    project?: string[];
  };
  actions: {
    assignTo?: string[];
    transitionTo?: string;
    sendNotification?: boolean;
    addLabel?: string;
  };
  order: number;
  active: boolean;
}

export function WorkflowApprovalPage() {
  const { projectId } = useParams();
  const { currentProject } = useStore();
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const [nodes, setNodes] = useState<WorkflowNode[]>([]);
  const [edges, setEdges] = useState<WorkflowEdge[]>([]);
  const [draft, setDraft] = useState<WorkflowDraft>({
    name: '',
    description: '',
    nodes: [],
    edges: [],
  });
  const [approvalRules, setApprovalRules] = useState<WorkflowApprovalRule[]>([]);
  const [newRuleName, setNewRuleName] = useState('');
  const [newRuleConditions, setNewRuleConditions] = useState<{
    status: string[];
    priority?: string[];
    assignee?: string[];
    labels?: string[];
    project?: string[];
  }>({ status: [] });
  const [newRuleActions, setNewRuleActions] = useState<{
    assignTo?: string[];
    transitionTo?: string;
    sendNotification?: boolean;
    addLabel?: string;
  }>({});

  useEffect(() => {
    // Load workflow draft and approval rules when project changes
    if (projectId) {
      phase4Api.workflowDrafts().then((items: any[]) => {
        if (items.length > 0) {
          const draftData = items[0];
          setDraft({
            id: draftData.id,
            name: draftData.name || 'Workflow Draft',
            description: draftData.description || '',
            nodes: (draftData.nodes || []).map((n: any) => ({
              id: n.id,
              label: n.label || 'Status',
              category: n.category || 'in_progress',
            })),
            edges: (draftData.edges || []).map((e: any) => ({
              id: e.id,
              source: e.source,
              target: e.target,
              label: e.label,
            })),
          });
        }
      }).catch((e) => setErr(e instanceof Error ? e.message : 'Failed to load workflow draft'));

      phase4Api.customFields().then((items: any[]) => {
        setApprovalRules(items.map((cf: any) => ({
          id: cf.id,
          name: cf.name,
          description: cf.description,
          conditions: cf.conditions || { status: [] },
          actions: cf.actions || { assignTo: [] },
          order: cf.order || 0,
          active: cf.active !== false,
        })));
      }).catch((e) => setErr(e instanceof Error ? e.message : 'Failed to load approval rules'));
    }
  }, [projectId]);

  const addNode = () => {
    const newNode: WorkflowNode = {
      id: `node-${Date.now()}`,
      label: `Status ${nodes.length + 1}`,
      category: 'in_progress',
    };
    setDraft(prev => ({
      ...prev,
      nodes: [...prev.nodes, newNode],
    }));
  };

  const removeNode = (nodeId: string) => {
    setDraft(prev => ({
      ...prev,
      nodes: prev.nodes.filter(n => n.id !== nodeId),
    }));
    setEdges(prev => prev.filter(e => e.source !== nodeId && e.target !== nodeId));
  };

  const addEdge = () => {
    const newEdge: WorkflowEdge = {
      id: `edge-${Date.now()}`,
      source: nodes[nodes.length - 1]?.id || '',
      target: '',
      label: '',
    };
    setDraft(prev => ({
      ...prev,
      edges: [...prev.edges, newEdge],
    }));
  };

  const removeEdge = (edgeId: string) => {
    setDraft(prev => ({
      ...prev,
      edges: prev.edges.filter(e => e.id !== edgeId),
    }));
  };

  const saveDraft = async () => {
    try {
      await phase4Api.saveWorkflowDraft({
        name: draft.name,
        description: draft.description,
        nodes: draft.nodes,
        edges: draft.edges,
      }).catch(() => {});
      setMsg('Workflow draft saved.');
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to save workflow draft');
    }
  };

  const publishDraft = async () => {
    try {
      await phase4Api.publishWorkflowDraft(draft.id!).catch(() => {});
      setMsg('Workflow published.');
      setNodes([]);
      setEdges([]);
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to publish workflow');
    }
  };

  const addApprovalRule = () => {
    const newRule: WorkflowApprovalRule = {
      id: `rule-${Date.now()}`,
      name: newRuleName || 'New Approval Rule',
      description: '',
      conditions: { ...newRuleConditions },
      actions: { ...newRuleActions },
      order: approvalRules.length,
      active: true,
    };
    setApprovalRules(prev => [...prev, newRule]);
    setNewRuleName('');
    setNewRuleConditions({ status: [] });
    setNewRuleActions({});
    setMsg('Approval rule added.');
  };

  const removeApprovalRule = (ruleId: string) => {
    setApprovalRules(prev => prev.filter(r => r.id !== ruleId));
    setMsg('Approval rule removed.');
  };

  if (!projectId) {
    return (
      <div className="p-8 text-center">
        <h1 className="text-2xl font-semibold text-fg">Select a Project</h1>
        <p className="text-fg-secondary mt-2">Choose a project to manage workflow approval rules.</p>
        <Button onClick={() => setProject(prev => ({ ...prev, id: 'project-1' }))}>Select Project</Button>
      </div>
    );
  }

  return (
    <div className="md:ml-64">
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg">
            <Shield className="h-5 w-5 text-primary" /> Workflow Approval Rules
          </h1>
          <Button size="sm" variant="secondary" onClick={() => setProject(prev => ({ ...prev, id: 'project-1' }))}>
            Select Project
          </Button>
        </div>

        {err ? (
          <Alert tone="critical" title="Error">{err}</Alert>
        ) : null}

        <Card className="p-6">
          {/* Workflow Draft Editor */}
          <Card className="p-4 mb-6">
            <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Workflow Draft</h2>
            <Divider />
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
              <div>
                <Input
                  placeholder="Draft name..."
                  value={draft.name}
                  onChange={(e) => setDraft(prev => ({ ...prev, name: e.target.value }))}
                  className="w-full mb-2"
                />
                <Textarea
                  placeholder="Description..."
                  value={draft.description}
                  onChange={(e) => setDraft(prev => ({ ...prev, description: e.target.value }))}
                  rows={2}
                  className="w-full mb-2"
                />
              </div>
              <div>
                <Button size="sm" variant="outline" onClick={addNode}>
                  <Plus className="mr-1 h-3 w-3" /> Add Status
                </Button>
                <Button size="sm" variant="outline" onClick={addEdge}>
                  <ArrowRight className="mr-1 h-3 w-3" /> Add Transition
                </Button>
              </div>
            </div>

            <div className="h-64 border border-border bg-surface overflow-auto">
              {draft.nodes.map((node) => (
                <div
                  key={node.id}
                  className="p-3 rounded bg-surface-secondary mb-2 cursor-pointer select-none"
                  style={{ borderLeft: node.category === 'start' ? '4px solid #10b981' : node.category === 'done' ? '4px solid #22c55e' : '4px solid #f59e0b' }}
                >
                  <div className="flex items-center justify-between mb-1">
                    <span className="font-medium text-fg">{node.label}</span>
                    <span className="text-xs text-fg-muted capitalize">{node.category}</span>
                  </div>
                </div>
              ))}
              {draft.edges.map((edge) => (
                <div
                  key={edge.id}
                  className="p-2 rounded bg-surface-secondary mb-2"
                  style={{ borderLeft: '3px solid #6b7280' }}
                >
                  <span className="text-xs text-fg-muted">{edge.source} → {edge.target}</span>
                  {edge.label && <span className="ml-2 text-xs text-fg-muted">({edge.label})</span>}
                  <Button size="icon" variant="ghost" className="text-fg-muted ml-2" onClick={() => removeEdge(edge.id)}>
                    <Trash2 className="h-3 w-3" />
                  </Button>
                </div>
              ))}
            </div>

            <div className="mt-4 flex gap-2">
              <Button size="sm" onClick={saveDraft}>Save Draft</Button>
              <Button size="sm" variant="primary" onClick={publishDraft} disabled={draft.nodes.length === 0}>
                {draft.id ? 'Publish' : 'Save & Publish'}
              </Button>
            </div>
          </Card>

          {/* Approval Rules */}
          <Card className="p-4">
            <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Approval Rules</h2>
            <Divider />
            {approvalRules.length === 0 ? (
              <p className="text-fg-muted">No approval rules defined.</p>
            ) : (
              <div className="space-y-3">
                {approvalRules.map((rule) => (
                  <Card key={rule.id} className="p-3 border border-border bg-surface">
                    <div className="flex items-between justify-between mb-2">
                      <span className="font-medium text-fg">{rule.name}</span>
                      <span className="text-xs text-fg-muted">{rule.order + 1}.</span>
                    </div>
                    <p className="text-xs text-fg-muted">{rule.description || ''}</p>
                    <div className="flex gap-2">
                      <Button size="icon" variant="ghost" className="text-fg-muted" onClick={() => removeApprovalRule(rule.id)}>
                        <Trash2 className="h-3 w-3" />
                      </Button>
                    </div>
                  </Card>
                ))}
              </div>
            )}

            {/* New Approval Rule Form */}
            <div className="mt-4 p-3 bg-surface rounded">
              <Input
                placeholder="Rule name..."
                value={newRuleName}
                onChange={(e) => setNewRuleName(e.target.value)}
                className="w-full mb-3"
              />
              <Select
                placeholder="Required status..."
                onChange={(e) => {
                  setNewRuleConditions(prev => ({ ...prev, status: [e.target.value] }));
                }}
                className="h-10 w-full mb-2"
              >
                <option value="">Any status</option>
                {/* Would load actual statuses */}
              </Select>
              <Select
                placeholder="Transition target..."
                onChange={(e) => setNewRuleActions(prev => ({ ...prev, transitionTo: e.target.value }))}
                className="h-10 w-full mb-2"
              >
                <option value="">No transition</option>
                {/* Would load actual statuses */}
              </Select>
              <Select
                placeholder="Assign to..."
                onChange={(e) => setNewRuleActions(prev => ({ ...prev, assignTo: [e.target.value] }))}
                className="h-10 w-full mb-2"
              >
                <option value="">No assignment</option>
                {/* Would load actual users */}
              </Select>
              <Select
                placeholder="Add label..."
                onChange={(e) => setNewRuleActions(prev => ({ ...prev, addLabel: e.target.value }))}
                className="h-10 w-full mb-2"
              >
                <option value="">No label</option>
                {/* Would load actual labels */}
              </Select>
              <Button size="sm" onClick={addApprovalRule} className="mt-2 w-full">
                {newRuleName ? 'Add Rule' : 'Enter rule name'}
              </Button>
            </div>
          </Card>
        </Card>
      </div>
    </div>
  );
}