import { useMemo, useState } from 'react';
import {
  DndContext,
  DragOverlay,
  KeyboardSensor,
  PointerSensor,
  closestCorners,
  useDraggable,
  useDroppable,
  useSensor,
  useSensors,
} from '@dnd-kit/core';
import type { DragEndEvent, DragStartEvent } from '@dnd-kit/core';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { ArrowLeft, ArrowRight, ChevronDown, ChevronRight, GripVertical, MessageSquare, Plus } from 'lucide-react';
import type { BoardColumn, WorkItem } from '@projectos/shared-types';
import { cn } from '@projectos/ui';
import { apiClient } from '@/configuration/env';
import { useToast } from '@/providers/ToastProvider';
import { useUIStore } from '@/stores/uiStore';
import { Avatar, Badge, Button, ErrorState, Skeleton } from '@/components/ui';
import { BlockedBadge, PriorityBadge, WorkTypeIcon } from '@/components/app/StatusBadges';
import { formatDate } from '@/utils/format';

function KanbanCard({
  item,
  onOpen,
  onMovePrev,
  onMoveNext,
  isOverlay = false,
}: {
  item: WorkItem;
  onOpen?: () => void;
  onMovePrev?: () => void;
  onMoveNext?: () => void;
  isOverlay?: boolean;
}) {
  const { attributes, listeners, setNodeRef, transform, isDragging } = useDraggable({
    id: item.id,
    data: { item },
    disabled: isOverlay,
  });

  const style = transform
    ? { transform: `translate3d(${transform.x}px, ${transform.y}px, 0)` }
    : undefined;

  return (
    <div
      ref={isOverlay ? undefined : setNodeRef}
      style={style}
      className={cn(
        'group rounded-lg border bg-surface p-3 shadow-sm transition-shadow',
        item.isBlocked ? 'border-critical/50' : 'border-border hover:border-border-strong hover:shadow-md',
        isDragging && 'opacity-40',
        isOverlay && 'shadow-lg rotate-[1deg]',
      )}
    >
      <div className="mb-1.5 flex items-center justify-between gap-1">
        <div className="flex items-center gap-1.5">
          <button
            type="button"
            aria-label={`Drag ${item.key}`}
            className="cursor-grab rounded p-0.5 text-fg-muted hover:bg-surface-hover active:cursor-grabbing"
            {...listeners}
            {...attributes}
          >
            <GripVertical className="h-3.5 w-3.5" />
          </button>
          <WorkTypeIcon typeKey={item.workTypeKey} className="h-3.5 w-3.5" />
          <span className="font-mono text-[11px] font-semibold text-primary">{item.key}</span>
        </div>
        <PriorityBadge priority={item.priority} />
      </div>

      <button
        type="button"
        onClick={onOpen}
        className="w-full text-left text-[13px] font-medium leading-snug text-fg hover:text-primary"
      >
        {item.summary}
      </button>

      {item.isBlocked || item.labels.length > 0 ? (
        <div className="mt-2 flex flex-wrap gap-1">
          {item.isBlocked ? <BlockedBadge reason={item.blockedReason} /> : null}
          {item.labels.slice(0, 2).map((l) => (
            <Badge key={l.id} tone="info" className="text-[10px]">
              {l.name}
            </Badge>
          ))}
        </div>
      ) : null}

      <div className="mt-2.5 flex items-center justify-between gap-2 text-[11px] text-fg-muted">
        <div className="flex items-center gap-2">
          <Avatar name={item.primaryOwnerName} size="sm" />
          {item.storyPoints !== null ? (
            <span className="rounded bg-surface-secondary px-1.5 py-0.5 font-mono text-[10px] tabular-nums text-fg-secondary">
              {item.storyPoints}pt
            </span>
          ) : null}
          {item.commentsCount > 0 ? (
            <span className="inline-flex items-center gap-0.5 tabular-nums">
              <MessageSquare className="h-3 w-3" /> {item.commentsCount}
            </span>
          ) : null}
        </div>
        <span className="tabular-nums">{formatDate(item.dueDate)}</span>
      </div>

      {/* Keyboard / Mobile alternative to drag-and-drop */}
      {!isOverlay && (onMovePrev || onMoveNext) ? (
        <div className="mt-2 flex items-center justify-between border-t border-border pt-1.5">
          <button
            type="button"
            disabled={!onMovePrev}
            onClick={onMovePrev}
            aria-label={`Move ${item.key} to previous column`}
            className="inline-flex items-center gap-0.5 rounded px-1.5 py-0.5 text-[10px] font-medium text-fg-muted hover:bg-surface-hover hover:text-fg disabled:opacity-30"
          >
            <ArrowLeft className="h-3 w-3" /> Prev
          </button>
          <button
            type="button"
            disabled={!onMoveNext}
            onClick={onMoveNext}
            aria-label={`Move ${item.key} to next column`}
            className="inline-flex items-center gap-0.5 rounded px-1.5 py-0.5 text-[10px] font-medium text-fg-muted hover:bg-surface-hover hover:text-fg disabled:opacity-30"
          >
            Next <ArrowRight className="h-3 w-3" />
          </button>
        </div>
      ) : null}
    </div>
  );
}

function ColumnContainer({
  column,
  items,
  collapsed,
  onToggleCollapse,
  onOpenItem,
  onQuickAdd,
  onMoveItem,
  colIndex,
  allColumns,
}: {
  column: BoardColumn;
  items: WorkItem[];
  collapsed: boolean;
  onToggleCollapse: () => void;
  onOpenItem: (id: string) => void;
  onQuickAdd: () => void;
  onMoveItem: (item: WorkItem, targetCol: BoardColumn) => void;
  colIndex: number;
  allColumns: BoardColumn[];
}) {
  const { setNodeRef, isOver } = useDroppable({ id: column.id });
  const overWip = column.wipLimit !== null && items.length > column.wipLimit;

  if (collapsed) {
    return (
      <div
        ref={setNodeRef}
        className="flex w-12 shrink-0 flex-col items-center gap-2 rounded-lg border border-border bg-surface-secondary/70 py-3"
      >
        <button
          type="button"
          onClick={onToggleCollapse}
          aria-label={`Expand ${column.name} column`}
          className="rounded p-1 text-fg-muted hover:bg-surface-hover hover:text-fg"
        >
          <ChevronRight className="h-4 w-4" />
        </button>
        <Badge tone={overWip ? 'critical' : 'neutral'}>{items.length}</Badge>
        <span className="text-xs font-semibold text-fg-secondary [writing-mode:vertical-rl]">
          {column.name}
        </span>
      </div>
    );
  }

  return (
    <section
      ref={setNodeRef}
      aria-label={`${column.name} column (${items.length} items)`}
      className={cn(
        'flex w-[280px] shrink-0 flex-col rounded-lg border bg-surface-secondary/60 transition-colors',
        isOver ? 'border-primary ring-2 ring-primary/20' : overWip ? 'border-warning' : 'border-border',
      )}
    >
      <div className="flex items-center justify-between gap-2 border-b border-border px-3 py-2.5">
        <div className="flex min-w-0 items-center gap-1.5">
          <button
            type="button"
            onClick={onToggleCollapse}
            aria-label={`Collapse ${column.name} column`}
            className="rounded p-0.5 text-fg-muted hover:text-fg"
          >
            <ChevronDown className="h-3.5 w-3.5" />
          </button>
          <h2 className="truncate text-xs font-semibold uppercase tracking-wide text-fg-secondary">
            {column.name}
          </h2>
          <Badge tone={overWip ? 'critical' : 'neutral'} className="tabular-nums">
            {items.length}
            {column.wipLimit ? ` / ${column.wipLimit}` : ''}
          </Badge>
        </div>
        <button
          type="button"
          onClick={onQuickAdd}
          aria-label={`Add task in ${column.name}`}
          className="rounded p-1 text-fg-muted hover:bg-surface-hover hover:text-fg"
        >
          <Plus className="h-3.5 w-3.5" />
        </button>
      </div>

      {overWip ? (
        <div className="border-b border-warning/30 bg-warning-soft px-3 py-1 text-[11px] font-medium text-warning-fg">
          WIP limit exceeded ({items.length}/{column.wipLimit})
        </div>
      ) : null}

      <div className="scroll-thin flex min-h-[200px] flex-1 flex-col gap-2 overflow-y-auto p-2.5">
        {items.length === 0 ? (
          <div className="flex h-24 items-center justify-center rounded-md border border-dashed border-border-strong text-xs text-fg-muted">
            Drop tasks here
          </div>
        ) : (
          items.map((it) => (
            <KanbanCard
              key={it.id}
              item={it}
              onOpen={() => onOpenItem(it.id)}
              onMovePrev={colIndex > 0 ? () => onMoveItem(it, allColumns[colIndex - 1]!) : undefined}
              onMoveNext={colIndex < allColumns.length - 1 ? () => onMoveItem(it, allColumns[colIndex + 1]!) : undefined}
            />
          ))
        )}
      </div>
    </section>
  );
}

export default function KanbanBoardPage() {
  const qc = useQueryClient();
  const { push } = useToast();
  const { setSelectedWorkItemId, setQuickCreateOpen } = useUIStore();

  const [collapsedCols, setCollapsedCols] = useState<Record<string, boolean>>({});
  const [activeItem, setActiveItem] = useState<WorkItem | null>(null);

  const boardsQ = useQuery({
    queryKey: ['boards'],
    queryFn: ({ signal }) => apiClient.listBoards(undefined, { signal }).then((r) => r.data),
  });
  const board = boardsQ.data?.[0];

  const itemsQ = useQuery({
    queryKey: ['boards', board?.id, 'items'],
    queryFn: ({ signal }) => (board ? apiClient.getBoardItems(board.id, { signal }).then((r) => r.data) : []),
    enabled: Boolean(board?.id),
  });

  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 6 } }),
    useSensor(KeyboardSensor),
  );

  const moveMutation = useMutation({
    mutationFn: ({ item, targetCol, position }: { item: WorkItem; targetCol: BoardColumn; position: number }) =>
      apiClient.moveBoardItem(board!.id, {
        workItemId: item.id,
        targetColumnId: targetCol.id,
        targetPosition: position,
        version: item.version,
      }),
    onMutate: async ({ item, targetCol, position }) => {
      await qc.cancelQueries({ queryKey: ['boards', board?.id, 'items'] });
      const prev = qc.getQueryData<WorkItem[]>(['boards', board?.id, 'items']);
      if (prev) {
        qc.setQueryData<WorkItem[]>(
          ['boards', board?.id, 'items'],
          prev.map((it) =>
            it.id === item.id
              ? { ...it, statusId: targetCol.defaultStatusId, statusName: targetCol.name, boardPosition: position }
              : it,
          ),
        );
      }
      return { prev };
    },
    onError: (err, _vars, ctx) => {
      if (ctx?.prev) {
        qc.setQueryData(['boards', board?.id, 'items'], ctx.prev);
      }
      push('Move rejected — restored previous position', {
        description: err instanceof Error ? err.message : 'Transition validation failed',
        tone: 'critical',
      });
    },
    onSuccess: (res) => {
      push(`Moved ${res.data.key} to ${res.data.statusName}`, { tone: 'success' });
      void qc.invalidateQueries({ queryKey: ['boards', board?.id, 'items'] });
      void qc.invalidateQueries({ queryKey: ['work-items'] });
      void qc.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });

  const itemsByCol = useMemo(() => {
    const map = new Map<string, WorkItem[]>();
    for (const col of board?.columns ?? []) map.set(col.id, []);
    for (const item of itemsQ.data ?? []) {
      const target = board?.columns.find((c) => c.statusIds.includes(item.statusId));
      if (target) {
        map.get(target.id)?.push(item);
      }
    }
    for (const arr of map.values()) {
      arr.sort((a, b) => a.boardPosition - b.boardPosition);
    }
    return map;
  }, [board?.columns, itemsQ.data]);

  const handleMove = (item: WorkItem, targetCol: BoardColumn) => {
    const targetItems = itemsByCol.get(targetCol.id) ?? [];
    const maxPos = targetItems.reduce((m, i) => Math.max(m, i.boardPosition), 0);
    moveMutation.mutate({ item, targetCol, position: maxPos + 1000 });
  };

  const onDragStart = (e: DragStartEvent) => {
    const found = (itemsQ.data ?? []).find((i) => i.id === e.active.id);
    if (found) setActiveItem(found);
  };

  const onDragEnd = (e: DragEndEvent) => {
    setActiveItem(null);
    if (!e.over || !board) return;
    const item = (itemsQ.data ?? []).find((i) => i.id === e.active.id);
    const targetCol = board.columns.find((c) => c.id === e.over?.id);
    if (!item || !targetCol) return;
    if (targetCol.statusIds.includes(item.statusId)) return;
    handleMove(item, targetCol);
  };

  if (boardsQ.isError || itemsQ.isError) {
    return <ErrorState message="Could not load Kanban board." onRetry={() => void boardsQ.refetch()} />;
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">
            {board?.name ?? 'Portfolio Delivery Board'}
          </h1>
          <p className="mt-1 text-sm text-fg-muted">
            8-stage workflow with WIP limits, optimistic drag-and-drop, backend transition validation, and keyboard/mobile Prev/Next controls.
          </p>
        </div>
        <Button onClick={() => setQuickCreateOpen(true)}>
          <Plus className="h-4 w-4" /> Add Task
        </Button>
      </div>

      {boardsQ.isLoading || itemsQ.isLoading ? (
        <div className="flex gap-4 overflow-x-auto pb-4">
          {Array.from({ length: 5 }).map((_, i) => <Skeleton key={i} className="h-96 w-[280px] shrink-0" />)}
        </div>
      ) : (
        <DndContext sensors={sensors} collisionDetection={closestCorners} onDragStart={onDragStart} onDragEnd={onDragEnd}>
          <div className="scroll-thin flex gap-3 overflow-x-auto pb-4">
            {(board?.columns ?? []).map((col, idx, all) => (
              <ColumnContainer
                key={col.id}
                column={col}
                items={itemsByCol.get(col.id) ?? []}
                collapsed={Boolean(collapsedCols[col.id])}
                onToggleCollapse={() => setCollapsedCols((p) => ({ ...p, [col.id]: !p[col.id] }))}
                onOpenItem={(id) => setSelectedWorkItemId(id)}
                onQuickAdd={() => setQuickCreateOpen(true)}
                onMoveItem={handleMove}
                colIndex={idx}
                allColumns={all}
              />
            ))}
          </div>
          <DragOverlay>
            {activeItem ? <KanbanCard item={activeItem} isOverlay /> : null}
          </DragOverlay>
        </DndContext>
      )}
    </div>
  );
}
