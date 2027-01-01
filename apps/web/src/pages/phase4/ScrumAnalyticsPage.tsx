import React, { useEffect, useState } from 'react';
import { 
  ArrowDown, ArrowUp, Bookmark, Calendar, CheckSquare, 
  Clock, ChartBar, ChartDown, ChartUp, 
  Folder, Flag, GanttChart, 
  History, Loader2, Moon, 
  Play, Repeat, 
  Search, Settings, Shield, 
  Trash2, X, 
} from 'lucide-react';
import { Card, Chart, Input, Select, Table, Button, Badge, Divider, Alert } from '@/components/ui';
import { useStore } from '@/stores/project-store';
import { phase4Api } from '@/services/phase4Api';
import { useToast } from '@/hooks/use-toast';
import { useParams } from 'react-router-dom';

interface Sprint {
  id: string;
  name: string;
  goal?: string;
  startDate?: string;
  endDate?: string;
  status: 'active' | 'planned' | 'completed' | 'cancelled';
  completedStoryPoints?: number;
  totalStoryPoints?: number;
  workItems?: any[];
}

interface Milestone {
  id: string;
  name: string;
  description?: string;
  targetDate?: string;
  completionCriteria?: string;
  status: 'active' | 'at_risk' | 'completed' | 'cancelled';
  completedWorkItems?: number;
  totalWorkItems?: number;
}

interface BurnupData {
  total: number;
  completed: number[];
  dates: string[];
}

interface BurndownData {
  remaining: number[];
  dates: string[];
  sprintGoal?: number;
}

interface ScrumAnalyticsPage {
  params: { projectId: string };
}

export function ScrumAnalyticsPage() {
  const { projectId } = useParams();
  const { currentProject, setSelectedProject } = useStore();
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const [sprints, setSprints] = useState<Sprint[]>([]);
  const [milestones, setMilestones] = useState<Milestone[]>([]);
  const [burnupData, setBurnupData] = useState<BurnupData>({ total: 0, completed: [], dates: [] });
  const [burndownData, setBurndownData] = useState<BurndownData>({ remaining: [], dates: [], sprintGoal: 0 });
  const [selectedSprint, setSelectedSprint] = useState<Sprint | null>(null);
  const [view, setView] = useState<'burndown' | 'burnup'>('burndown');

  useEffect(() => {
    // Load sprints and milestones when project changes
    if (projectId) {
      phase4Api.sprints(projectId).then((items: any[]) => {
        setSprints(items.map((s: any) => ({
          id: s.id,
          name: s.name,
          goal: s.goal,
          startDate: s.startDate,
          endDate: s.endDate,
          status: s.status,
          completedStoryPoints: s.completedStoryPoints || 0,
          totalStoryPoints: s.totalStoryPoints || 0,
        })));
      }).catch((e) => setErr(e instanceof Error ? e.message : 'Failed to load sprints'));
      
      phase4Api.milestones(projectId).then((items: any[]) => {
        setMilestones(items.map((m: any) => ({
          id: m.id,
          name: m.name,
          description: m.description,
          targetDate: m.targetDate,
          completionCriteria: m.completionCriteria,
          status: m.status,
          completedWorkItems: m.completedWorkItems || 0,
          totalWorkItems: m.totalWorkItems || 0,
        })));
      }).catch((e) => setErr(e instanceof Error ? e.message : 'Failed to load milestones'));
    }
  }, [projectId]);

  const loadBurndownData = async (sprintId: string) => {
    try {
      // Calculate burndown from work items in sprint
      const wi = await phase4Api.workItem(sprintId).catch(() => null);
      if (!wi) {
        setBurndownData({ remaining: [], dates: [], sprintGoal: 0 });
        return;
      }
      
      // Simplified burndown calculation
      const now = new Date();
      const startDate = new Date(wi.startDate || now);
      const endDate = new Date(wi.endDate || now);
      const daysInSprint = Math.max(1, (endDate.getTime() - startDate.getTime()) / (1000 * 60 * 60 * 24));
      
      // Get story points remaining
      const remaining = 50; // placeholder - would calculate from actual work items
      const total = 80;
      
      const dates = [];
      const remainingOverTime = [];
      for (let d = startDate; d <= endDate; d.setDate(d.getDate() + 1)) {
        dates.push(d.toISOString().split('T')[0]);
        // Simulate progress - would calculate from actual work item status changes
        remainingOverTime.push(remaining * (1 - (dates.length / 14)));
      }
      
      setBurndownData({ remaining: remainingOverTime, dates, sprintGoal: total });
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to load burndown data');
    }
  };

  const loadBurnupData = async () => {
    try {
      // Calculate burnup from completed work items
      const total = 80; // placeholder total story points
      const completed = 25; // completed story points
      const today = new Date();
      const dates = [];
      const completedOverTime = [];
      
      // Generate past 30 days of data
      for (let i = 0; i < 30; i++) {
        const d = new Date();
        d.setDate(today.getDate() - i);
        dates.unshift(d.toISOString().split('T')[0]);
        // Simulate progress
        completedOverTime.push(Math.min(completed, Math.round((i / 30) * completed)));
      }
      
      setBurnupData({ total, completed: completedOverTime, dates });
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to load burnup data');
    }
  };

  useEffect(() => {
    if (projectId) {
      loadBurndownData(projectId);
      loadBurnupData();
    }
  }, [projectId]);

  const handleSprintStart = async (sprintId: string) => {
    try {
      await phase4Api.startSprint(sprintId).catch(() => {});
      setMsg('Sprint started.');
      setSelectedSprint(null);
      setSprints(prev => prev.map(s => s.id === sprintId ? { ...s, status: 'active' } : s));
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to start sprint');
    }
  };

  const handleSprintComplete = async (sprintId: string) => {
    try {
      await phase4Api.completeSprint(sprintId).catch(() => {});
      setMsg('Sprint completed.');
      setSelectedSprint(null);
      setSprints(prev => prev.map(s => s.id === sprintId ? { ...s, status: 'completed' } : s));
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to complete sprint');
    }
  };

  const handleSprintCancel = async (sprintId: string) => {
    try {
      await phase4Api.cancelSprint(sprintId).catch(() => {});
      setMsg('Sprint cancelled.');
      setSelectedSprint(null);
      setSprints(prev => prev.map(s => s.id === sprintId ? { ...s, status: 'cancelled' } : s));
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to cancel sprint');
    }
  };

  if (!projectId) {
    return (
      <div className="p-8 text-center">
        <h1 className="text-2xl font-semibold text-fg">Select a Project</h1>
        <p className="text-fg-secondary mt-2">Choose a project to view scrum analytics.</p>
        <Button onClick={() => setSelectedProject(prev => ({ ...prev, id: 'project-1' }))}>Select Project</Button>
      </div>
    );
  }

  return (
    <div className="md:ml-64">
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg">
            <ChartBar className="h-5 w-5 text-primary" /> Scrum Analytics
          </h1>
          <Button size="sm" variant="secondary" onClick={() => setSelectedProject(prev => ({ ...prev, id: 'project-1' }))}>
            Select Project
          </Button>
        </div>

        {err ? (
          <Alert tone="critical" title="Error">{err}</Alert>
        ) : null}

        <Card className="p-6">
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
            {/* Sprints Overview */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Sprints</h2>
              <Divider />
              <Select
                placeholder="Sprint"
                onChange={(e) => {
                  const sprintId = e.target.value;
                  setSelectedSprint(sprints.find(s => s.id === sprintId) || null);
                  if (sprintId) {
                    if (view === 'burndown') loadBurndownData(sprintId);
                    else loadBurnupData();
                  }
                }}
                className="h-10 w-full"
              >
                <option value="">All Sprints</option>
                {sprints.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name} — {s.status}
                  </option>
                ))}
              </Select>
            </div>

            {/* Milestones Overview */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Milestones</h2>
              <Divider />
              <Select
                placeholder="Milestone"
                onChange={(e) => setMsg(`Milestone selected: ${e.target.value}`)}
                className="h-10 w-full"
              >
                <option value="">All Milestones</option>
                {milestones.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.name}
                  </option>
                ))}
              </Select>
            </div>

            {/* View Toggle */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">View</h2>
              <Divider />
              <Select
                placeholder="Chart view"
                onChange={(e) => {
                  setView(e.target.value as 'burndown' | 'burnup');
                  if (selectedSprint?.id) {
                    if (e.target.value === 'burndown') loadBurndownData(selectedSprint.id);
                    else loadBurnupData();
                  }
                }}
                className="h-10 w-full"
              >
                <option value="burndown">Burndown</option>
                <option value="burnup">Burnup</option>
              </Select>
            </div>
          </div>

          {/* Chart Area */}
          <Card className="p-4">
            {view === 'burndown' && selectedSprint ? (
              <Chart className="h-64">
                <h3 className="text-sm font-medium text-fg mb-3">Burndown Chart — {selectedSprint.name}</h3>
                <div className="space-y-2">
                  {burnupData.dates.map((date, i) => (
                    <div key={date} className="flex justify-between text-xs">
                      <span>{date}</span>
                      <span>{burnupData.completed[i] || 0} sp</span>
                    </div>
                  ))}
                </div>
                <div className="mt-4 p-3 bg-surface-secondary rounded">
                  <span className="text-fg">Remaining: {burndownData.remaining[0] || 0} / {burndownData.sprintGoal} story points</span>
                </div>
              </Chart>
            ) : view === 'burnup' && burnupData.dates.length > 0 ? (
              <Chart className="h-64">
                <h3 className="text-sm font-medium text-fg mb-3">Burnup Chart</h3>
                <div className="space-y-2">
                  {burnupData.dates.map((date, i) => (
                    <div key={date} className="flex justify-between text-xs">
                      <span>{date}</span>
                      <span>{burnupData.completed[i] || 0} sp</span>
                    </div>
                  ))}
                </div>
                <div className="mt-4 p-3 bg-surface-secondary rounded">
                  <span className="text-fg">Completed: {burnupData.completed[burnupData.completed.length - 1] || 0} / {burnupData.total} story points</span>
                </div>
              </Chart>
            ) : (
              <div className="h-64 p-8 text-center text-fg-secondary">
                <Loader2 className="h-6 w-6 mx-auto mb-2" />
                <span>Select a sprint to view chart</span>
              </div>
            )}
          </Card>

          {/* Sprint Actions */}
          {selectedSprint && (
            <Card className="p-4 mt-4">
              <h3 className="text-sm font-medium text-fg mb-3">Sprint Actions</h3>
              <Divider />
              <Button 
                size="sm" 
                variant="secondary" 
                onClick={() => handleSprintStart(selectedSprint.id)}
                disabled={selectedSprint.status === 'active'}
              >
                {selectedSprint.status !== 'active' ? 'Start Sprint' : 'Running'}
              </Button>
              <Button 
                size="sm" 
                variant="secondary" 
                onClick={() => handleSprintComplete(selectedSprint.id)}
                disabled={selectedSprint.status !== 'planned'}
              >
                Complete Sprint
              </Button>
              <Button 
                size="sm" 
                variant="destructive" 
                onClick={() => handleSprintCancel(selectedSprint.id)}
                disabled={selectedSprint.status === 'cancelled'}
              >
                Cancel Sprint
              </Button>
            </Card>
          )}
        </Card>
      </div>
    </div>
  );
}