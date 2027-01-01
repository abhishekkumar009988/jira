package phase4

import (
	"strings"
	"testing"
)

func TestStructuredQueryParser(t *testing.T) {
	conds, err := ParseStructuredQuery(`project = STAR AND status = "In Progress" AND priority IN ("Critical", "High") AND dueDate < today()`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conds) != 4 {
		t.Fatalf("expected 4 conditions, got %d", len(conds))
	}
	clauses, args, err := BuildParameterizedWhere(conds, "22222222-2222-4222-8222-222222222201", 2)
	if err != nil {
		t.Fatalf("unexpected build error: %v", err)
	}
	joined := strings.Join(clauses, " AND ")
	if !strings.Contains(joined, "CURRENT_DATE") || !strings.Contains(joined, "IN (") {
		t.Fatalf("unexpected SQL where: %s", joined)
	}
	if len(args) != 4 {
		t.Fatalf("expected 4 bound args, got %d (%v)", len(args), args)
	}

	// Reject disallowed fields (SQL injection protection)
	if _, err := ParseStructuredQuery(`password = "secret"`); err == nil {
		t.Fatal("expected disallowed field error for password")
	}
	if _, err := ParseStructuredQuery(`1=1; DROP TABLE work_items`); err == nil {
		t.Fatal("expected parse error for malicious query")
	}
	// currentUser() resolves safely to bound parameter
	cu, err := ParseStructuredQuery(`assignee = currentUser()`)
	if err != nil {
		t.Fatal(err)
	}
	_, cuArgs, err := BuildParameterizedWhere(cu, "user-abc-123", 2)
	if err != nil || cuArgs[0] != "user-abc-123" {
		t.Fatalf("expected currentUser bound to user-abc-123, got %v err=%v", cuArgs, err)
	}
}

func TestEvalFormulaEdgeCases(t *testing.T) {
	longExpr := strings.Repeat("1+", 200) + "1"
	if _, err := EvalFormula(longExpr, nil); err == nil {
		t.Fatal("expected length limit error")
	}
	v, err := EvalFormula("100 / (2 + 3)", nil)
	if err != nil || v != 20 {
		t.Fatalf("expected 20, got %v err=%v", v, err)
	}
}
