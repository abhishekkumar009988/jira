package phase4

import (
	"testing"
)

func TestCalculateProgressMethods(t *testing.T) {
	items := []ProgressItem{
		{ID: "epic-1", StatusName: "In Progress", StatusCategory: "in_progress", IsParent: true, EstimateMinutes: 600},
		{ID: "t1", StatusName: "Done", StatusCategory: "done", EstimateMinutes: 120},
		{ID: "t2", StatusName: "In Progress", StatusCategory: "in_progress", EstimateMinutes: 120},
		{ID: "t3", StatusName: "Blocked", StatusCategory: "in_progress", IsBlocked: true, EstimateMinutes: 0},
		{ID: "t4", StatusName: "Done", StatusCategory: "cancelled", EstimateMinutes: 60},
	}

	c := CalculateProgress(items, "count", "preserve_previous", nil)
	if c.EligibleCount != 3 || c.ExcludedParentCnt != 1 || c.CompletedCount != 1 {
		t.Fatalf("unexpected count breakdown: %+v", c)
	}
	if c.Percent != 33.33 {
		t.Fatalf("expected 33.33, got %v", c.Percent)
	}

	w := CalculateProgress(items, "weighted_estimate", "preserve_previous", nil)
	if w.Percent != 50 || w.UnestimatedCount != 1 {
		t.Fatalf("expected 50%% weighted with 1 unestimated, got %+v", w)
	}

	sZero := CalculateProgress(items, "stage_weight", "zero", nil)
	// (100 + 40 + 0) / 3 = 46.67
	if sZero.Percent != 46.67 {
		t.Fatalf("expected 46.67 stage_weight zero-blocked, got %v", sZero.Percent)
	}

	empty := CalculateProgress(nil, "count", "preserve_previous", nil)
	if empty.Percent != 0 || empty.EligibleCount != 0 {
		t.Fatalf("zero denominator must return 0 safely: %+v", empty)
	}
}

func TestEvalFormulaSafe(t *testing.T) {
	v, err := EvalFormula("(estimate - spent) * 2 + points", map[string]float64{"estimate": 10, "spent": 4, "points": 3})
	if err != nil || v != 15 {
		t.Fatalf("expected 15, got %v err=%v", v, err)
	}
	if _, err := EvalFormula("10 / 0", nil); err == nil {
		t.Fatal("expected division by zero error")
	}
	if _, err := EvalFormula("drop; table users", nil); err == nil {
		t.Fatal("expected disallowed character error")
	}
	if _, err := EvalFormula("unknown_var + 1", map[string]float64{}); err == nil {
		t.Fatal("expected unknown identifier error")
	}
}

func TestValidateWorkflowGraph(t *testing.T) {
	validNodes := []WorkflowNode{
		{ID: "todo", Label: "To Do", Category: "start"},
		{ID: "prog", Label: "In Progress", Category: "in_progress"},
		{ID: "done", Label: "Done", Category: "done"},
	}
	validEdges := []WorkflowEdge{
		{ID: "e1", Source: "todo", Target: "prog"},
		{ID: "e2", Source: "prog", Target: "done"},
		{ID: "e3", Source: "done", Target: "todo"}, // intentional reopen loop
	}
	if errs := ValidateWorkflowGraph(validNodes, validEdges); len(errs) != 0 {
		t.Fatalf("expected valid graph, got %v", errs)
	}

	orphanNodes := append(validNodes, WorkflowNode{ID: "orphan", Label: "Orphan", Category: "todo"})
	if errs := ValidateWorkflowGraph(orphanNodes, validEdges); len(errs) == 0 {
		t.Fatal("expected unreachable status error")
	}
}
