import React, { useEffect, useState } from 'react';
import { 
  ArrowLeft, ArrowRight, CheckSquare, Circle, 
  Columns, DragHandle, Grid, 
  LayerGroup, List, Loader2, 
  Menu, Minimize, Plus, 
  Search, Settings, Sort, 
  Trash2, X, 
} from 'lucide-react';
import { ReactFlow, Background, Controls, type Edge, type Node } from '@xyflow/react';
import '@xyflow/react/dist/style.css';
import { Alert, Badge, Button, Card, Divider, Input, Select, Slider } from '@/components/ui';
import { useStore } '@/stores/project-store';
import { phase4Api } from '@/services/phase4Api';
import { useToast } from '@/hooks/use-toast';

interface ColumnConfig {
  id: string;
  name: string;
  wipLimit?: number;
}

interface BoardConfig {
  id: string;
  name: string;
  columns: ColumnConfig[];
  swimlaneBy?: 'assignee' | 'team' | 'epic' | 'priority' | 'none';
}

export function KanbanBoardPage() {
  const { 
    projects, setProject, 
    currentProject, workItems, 
    setWorkItems, columns, 
    setColumns, activeBoard,
    setActiveBoard
  } = useStore();

  const [boardConfig, setBoardConfig] = useState<BoardConfig>({
    id: 'default',
    name: 'My Board',
    columns: [
      { id: 'backlog', name: 'Backlog', wipLimit: 0 },
      { id: 'todo', name: 'To Do', wipLimit: 0 },
      { id: 'in_progress', name: 'In Progress', wipLimit: 4 },
      { id: 'review', name: 'Review', wipLimit: 2 },
      { id: 'done', name: 'Done', wipLimit: 0 },
    ],
    swimlaneBy: 'assignee',
  });

  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  useEffect(() => {
    // Load board and work items when project changes
    if (currentProject) {
      phase4Api.backlog(currentProject.id).then((items: any[]) => {
        setWorkItems(items);
      }).catch((e) => setErr(e instanceof Error ? e.message : 'Failed to load backlog'));
    }
  }, [currentProject]);

  const handleDragEnd = (event: any) => {
    const { source, destination, active } = event;
    if (!destination) return;

    // Get the dragged item and its new position
    const [sourceColumn, sourceIndex] = source.droppableId.split('-');
    const [destColumn, destIndex] = destination.droppableId.split('-');

    if (sourceColumn === destColumn && sourceIndex === destIndex) return;

    // Update work item status/column
    const workItem = workItems.find(wi => wi.id === active.id);
    if (workItem) {
      // Find the target column's status
      const targetColumn = columns.find(c => c.id === destColumn);
      if (targetColumn) {
        // Update work item - this would call the API
        phase4Api.updateWorkItem(active.id, {
          statusId: targetColumn.name.toLowerCase(),
        }).catch(() => {});
      }
    }
  };

  const addWorkItem = async () => {
    try {
      const newWi = await phase4Api.createWorkItem({
        key: `NEW-${Date.now()}`,
        summary: 'New work item',
        description: '',
        statusId: 'todo',
        projectId: currentProject?.id || '',
      }).catch(() => null);
      
      if (newWi) {
        setWorkItems(prev => [...prev, newWi]);
        setMsg('Work item created.');
      }
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to create work item');
    }
  };

  if (!currentProject) {
    return (
      <div className="p-8 text-center">
        <h1 className="text-2xl font-semibold text-fg">Select a Project</h1>
        <p className="text-fg-secondary mt-2">Choose a project from the sidebar to view its Kanban board.</p>
        <Button onClick={() => setProject(prev => ({ ...prev, id: 'project-1' }))}>Create Project</Button>
      </div>
    );
  }

  return (
    <div className="md:ml-64">
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <h1 className="flex items-center gap-2 text-2xl font-semibold text-fg">
            <LayerGroup className="h-5 w-5 text-primary" /> Kanban Board
          </h1>
          <div className="flex items-center gap-2">
            <Button size="sm" variant="secondary" onClick={addWorkItem}>
              <Plus className="mr-1 h-4 w-4" /> Create Work Item
            </Button>
            <Button size="sm" variant="secondary" onClick={() => setActiveBoard(prev => ({ ...prev, columns: [] }))}>
              <X className="mr-1 h-4 w-4" /> Close
            </Button>
          </div>
        </div>

        {err ? (
          <Alert tone="critical" title="Error">{err}</Alert>
        ) : null}

        <Card className="p-6">
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
            {/* Column configuration */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Columns</h2>
              <Divider />
              <Button size="sm" variant="outline" onClick={() => setBoardConfig(prev => ({ ...prev, columns: [] }))}>
                Clear Columns
              </Button>
              {boardConfig.columns.map((col) => (
                <Card key={col.id} className="p-4 mb-2 border border-border bg-surface">
                  <div className="flex items-center justify-between mb-2">
                    <span className="font-medium text-fg">{col.name}</span>
                    <span className="text-xs text-fg-muted">WIP: {col.wipLimit || 'unlimited'}</span>
                  </div>
                  <Input
                    placeholder="Add column name..."
                    onChange={(e) => {
                      setBoardConfig(prev => ({
                        ...prev,
                        columns: prev.columns.map(c => c.id === col.id ? { ...c, name: e.target.value } : c),
                      }));
                    }}
                  />
                  <Button size="sm" variant="secondary" onClick={() => {
                    setBoardConfig(prev => ({
                      ...prev,
                      columns: prev.columns.filter(c => c.id !== col.id),
                    }));
                  }}>
                    <Trash2 className="mr-1 h-3 w-3" /> Remove
                  </Button>
                </Card>
              ))}
              <Button size="sm" variant="outline" onClick={() => setBoardConfig(prev => ({ ...prev, columns: prev.columns.concat([{ id: `col-${Date.now()}`, name: 'New Column', wipLimit: 0 }] })))}>Add Column</Button>
            </div>

            {/* Board settings */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Board Settings</h2>
              <Divider />
              <Select
                placeholder="Swimlane by"
                value={boardConfig.swimlaneBy || ''}
                onChange={(e) => setBoardConfig(prev => ({ ...prev, swimlaneBy: e.target.value }))}
                className="h-10"
              >
                <Select.Item value="assignee">Assignee</Select.Item>
                <Select.Item value="team">Team</Select.Item>
                <Select.Item value="epic">Epic/Story</Select.Item>
                <Select.Item value="priority">Priority</Select.Item>
                <Select.Item value="none">None</Select.Item>
              </Select>
            </div>

            {/* Work item creation */}
            <div>
              <h2 className="text-sm font-medium text-fg-muted uppercase tracking-wider">Add Work Item</h2>
              <Divider />
              <Input
                placeholder="Summary..."
                onChange={(e) => setNewItemSummary(e.target.value)}
                className="w-full mb-2"
              />
              <Select
                placeholder="Assignee"
                className="h-10 w-full"
              >
                <Select.Item value="currentUser">Current User</Select.Item>
                {/* Would load actual assignees */}
              </Select>
              <Button size="sm" onClick={addWorkItem}>Create</Button>
            </div>
          </div>

          {/* Kanban Board */}
          <Card className="p-4">
            {/* Board toolbar */}
            <div className="flex flex-col lg:flex-row gap-4 mb-4">
              <Select
                placeholder="Filter by status..."
                className="flex-1 h-10"
              >
                <option value="all">All</option>
                {/* Would filter by statuses */}
              </Select>
              <Select
                placeholder="Swimlane..."
                className="flex-1 h-10"
              >
                <option value="none">None</option>
                {/* Would filter by swimlane criteria */}
              </Select>
            </div>

            {/* The Kanban board using xyflow */}
            <div className="space-y-4" style={{ minHeight: '400px' }}>
              {/* Columns are rendered as droppable containers */}
              {columns.map((column) => (
                <div
                  key={column.id}
                  className="p-4 border rounded bg-surface min-h-[120px]"
                  style={{
                    borderLeft: column.wipLimit ? `4px solid ${column.name === 'In Progress' ? 'primary' : 'fg'}` : 'none',
                  }}
                >
                  <div className="flex items-center justify-between mb-2">
                    <span className="font-medium text-fg">{column.name}</span>
                    <span className="text-xs text-fg-muted">{column.wipLimit || '—'}</span>
                  </div>
                  
                  {/* Work items in this column */}
                  {workItems
                    .filter((wi) => wi.statusId === column.name.toLowerCase() || column.name === 'All')
                    .map((wi) => (
                      <div
                        key={wi.id}
                        className="p-3 rounded bg-surface-secondary mb-2 cursor-move select-none"
                        draggable={true}
                        onDragStart={(e) => {
                          e.dataTransfer.setData('text/plain', wi.id);
                          e.dataTransfer.setData('application/json', JSON.stringify({
                            id: wi.id,
                            summary: wi.summary,
                            status: wi.statusId,
                          }));
                        }}
                        style={{
                          background: wi.statusId === column.name.toLowerCase() ? 'rgba(59, 130, 246, 0.1)' : 'transparent',
                          borderLeft: '3px solid ' + (wi.statusId === column.name.toLowerCase() ? 'primary' : 'transparent'),
                        }}
                      >
                        <div className="font-medium text-fg truncate" title={wi.summary}>
                          {wi.key}: {wi.summary}
                        </div>
                        <div className="text-xs text-fg-muted">{wi.priority || '—'}</div>
                        <Button size="icon" variant="ghost" className="mt-1 text-fg-muted" title="Move to next column">
                          <ArrowRight className="h-3 w-3" />
                        </Button>
                      </div>
                    ))}
                  {workItems.filter((wi) => wi.statusId === column.name.toLowerCase()).length === 0 && (
                    <div className="text-xs text-fg-muted py-2 text-center">No items</div>
                  )}
                </div>
              ))}

              {/* Add new work item here */}
              <div
                className="p-4 border-2 border-dashed border-border bg-surface-secondary text-center cursor-pointer select-none min-h-[80px]"
                onClick={addWorkItem}
              >
                <Plus className="h-5 w-5 text-fg-muted mb-2" />
                <span className="text-fg-muted">Add Work Item</span>
              </div>
            </div>
          </Card>
        </Card>
      </div>
    </div>
  );
}