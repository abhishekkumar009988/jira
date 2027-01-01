package phase4

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// ProgressItem represents an eligible leaf work item for progress rollups.
type ProgressItem struct {
	ID              string
	StatusName      string
	StatusCategory  string // todo | in_progress | review | done | cancelled
	IsBlocked       bool
	IsParent        bool
	EstimateMinutes int
}

// ProgressResult captures server-authoritative progress breakdown.
type ProgressResult struct {
	Method            string  `json:"method"`
	BlockedPolicy     string  `json:"blockedPolicy"`
	Percent           float64 `json:"percent"`
	EligibleCount     int     `json:"eligibleCount"`
	CompletedCount    int     `json:"completedCount"`
	BlockedCount      int     `json:"blockedCount"`
	UnestimatedCount  int     `json:"unestimatedCount"`
	ExcludedParentCnt int     `json:"excludedParentCount"`
	TotalEstimateMin  int     `json:"totalEstimateMinutes"`
	DoneEstimateMin   int     `json:"doneEstimateMinutes"`
	Explanation       string  `json:"explanation"`
}

// DefaultStageWeights mirrors Phase 4.12 defaults.
var DefaultStageWeights = map[string]float64{
	"Backlog":           0,
	"To Do":             0,
	"In Progress":       40,
	"Blocked":           40,
	"Code Review":       70,
	"Ready for QA":      75,
	"Testing":           85,
	"Ready for Release": 95,
	"Done":              100,
}

// CalculateProgress computes deterministic project/sprint/milestone progress without double-counting parent items.
func CalculateProgress(items []ProgressItem, method, blockedPolicy string, weights map[string]float64) ProgressResult {
	if method == "" {
		method = "stage_weight"
	}
	if blockedPolicy == "" {
		blockedPolicy = "preserve_previous"
	}
	if len(weights) == 0 {
		weights = DefaultStageWeights
	}
	res := ProgressResult{Method: method, BlockedPolicy: blockedPolicy}
	var stageSum float64
	for _, it := range items {
		if it.StatusCategory == "cancelled" {
			continue
		}
		if it.IsParent {
			res.ExcludedParentCnt++
			continue
		}
		res.EligibleCount++
		isDone := it.StatusCategory == "done"
		if isDone {
			res.CompletedCount++
		}
		if it.IsBlocked && !isDone {
			res.BlockedCount++
		}
		if it.EstimateMinutes <= 0 {
			res.UnestimatedCount++
		} else {
			res.TotalEstimateMin += it.EstimateMinutes
			if isDone {
				res.DoneEstimateMin += it.EstimateMinutes
			}
		}
		w, ok := weights[it.StatusName]
		if !ok {
			switch it.StatusCategory {
			case "done":
				w = 100
			case "review":
				w = 75
			case "in_progress":
				w = 40
			default:
				w = 0
			}
		}
		if it.IsBlocked && !isDone {
			switch blockedPolicy {
			case "zero":
				w = 0
			case "half":
				w = w * 0.5
			}
		}
		stageSum += w
	}

	if res.EligibleCount == 0 {
		res.Explanation = "No eligible leaf work items."
		return res
	}

	switch method {
	case "count":
		res.Percent = round2(float64(res.CompletedCount) / float64(res.EligibleCount) * 100)
		res.Explanation = fmt.Sprintf("%d/%d completed eligible leaf items (%d parent items excluded to prevent double counting).", res.CompletedCount, res.EligibleCount, res.ExcludedParentCnt)
	case "weighted_estimate":
		if res.TotalEstimateMin == 0 {
			res.Percent = 0
			res.Explanation = fmt.Sprintf("0%s — all %d eligible items are unestimated.", "%", res.UnestimatedCount)
		} else {
			res.Percent = round2(float64(res.DoneEstimateMin) / float64(res.TotalEstimateMin) * 100)
			res.Explanation = fmt.Sprintf("%d/%d estimated minutes completed (%d unestimated items reported separately).", res.DoneEstimateMin, res.TotalEstimateMin, res.UnestimatedCount)
		}
	default:
		res.Method = "stage_weight"
		res.Percent = round2(stageSum / float64(res.EligibleCount))
		res.Explanation = fmt.Sprintf("Average workflow stage weight across %d eligible leaf items (blocked policy: %s).", res.EligibleCount, blockedPolicy)
	}
	return res
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// --- Allowlisted Safe Formula Evaluator (No JS/SQL/Eval) ---

type exprParser struct {
	tokens []string
	pos    int
	vars   map[string]float64
	steps  int
}

// EvalFormula evaluates a bounded arithmetic formula using only +, -, *, /, parentheses, numbers, and allowed variables.
func EvalFormula(expr string, vars map[string]float64) (float64, error) {
	if len(expr) > 256 {
		return 0, fmt.Errorf("formula exceeds maximum length (256 chars)")
	}
	tokens, err := tokenizeFormula(expr)
	if err != nil {
		return 0, err
	}
	if len(tokens) == 0 {
		return 0, fmt.Errorf("empty formula")
	}
	p := &exprParser{tokens: tokens, vars: vars}
	val, err := p.parseAddSub()
	if err != nil {
		return 0, err
	}
	if p.pos != len(p.tokens) {
		return 0, fmt.Errorf("unexpected token %q", p.tokens[p.pos])
	}
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, fmt.Errorf("formula produced non-finite result")
	}
	return round2(val), nil
}

func tokenizeFormula(expr string) ([]string, error) {
	var out []string
	i := 0
	for i < len(expr) {
		r := rune(expr[i])
		if unicode.IsSpace(r) {
			i++
			continue
		}
		if strings.ContainsRune("+-*/()", r) {
			out = append(out, string(r))
			i++
			continue
		}
		if unicode.IsDigit(r) || r == '.' {
			j := i
			for j < len(expr) && (unicode.IsDigit(rune(expr[j])) || expr[j] == '.') {
				j++
			}
			out = append(out, expr[i:j])
			i = j
			continue
		}
		if unicode.IsLetter(r) || r == '_' {
			j := i
			for j < len(expr) && (unicode.IsLetter(rune(expr[j])) || unicode.IsDigit(rune(expr[j])) || expr[j] == '_') {
				j++
			}
			out = append(out, expr[i:j])
			i = j
			continue
		}
		return nil, fmt.Errorf("disallowed character %q in formula", r)
	}
	if len(out) > 64 {
		return nil, fmt.Errorf("formula complexity limit exceeded")
	}
	return out, nil
}

func (p *exprParser) tick() error {
	p.steps++
	if p.steps > 128 {
		return fmt.Errorf("formula evaluation step limit exceeded")
	}
	return nil
}

func (p *exprParser) parseAddSub() (float64, error) {
	left, err := p.parseMulDiv()
	if err != nil {
		return 0, err
	}
	for p.pos < len(p.tokens) && (p.tokens[p.pos] == "+" || p.tokens[p.pos] == "-") {
		if err := p.tick(); err != nil {
			return 0, err
		}
		op := p.tokens[p.pos]
		p.pos++
		right, err := p.parseMulDiv()
		if err != nil {
			return 0, err
		}
		if op == "+" {
			left += right
		} else {
			left -= right
		}
	}
	return left, nil
}

func (p *exprParser) parseMulDiv() (float64, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return 0, err
	}
	for p.pos < len(p.tokens) && (p.tokens[p.pos] == "*" || p.tokens[p.pos] == "/") {
		if err := p.tick(); err != nil {
			return 0, err
		}
		op := p.tokens[p.pos]
		p.pos++
		right, err := p.parsePrimary()
		if err != nil {
			return 0, err
		}
		if op == "*" {
			left *= right
		} else {
			if right == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			left /= right
		}
	}
	return left, nil
}

func (p *exprParser) parsePrimary() (float64, error) {
	if err := p.tick(); err != nil {
		return 0, err
	}
	if p.pos >= len(p.tokens) {
		return 0, fmt.Errorf("unexpected end of formula")
	}
	tok := p.tokens[p.pos]
	p.pos++
	if tok == "(" {
		v, err := p.parseAddSub()
		if err != nil {
			return 0, err
		}
		if p.pos >= len(p.tokens) || p.tokens[p.pos] != ")" {
			return 0, fmt.Errorf("missing closing parenthesis")
		}
		p.pos++
		return v, nil
	}
	if v, err := strconv.ParseFloat(tok, 64); err == nil {
		return v, nil
	}
	if v, ok := p.vars[tok]; ok {
		return v, nil
	}
	return 0, fmt.Errorf("unknown identifier %q", tok)
}

// --- Workflow Graph Validator (Phase 4.08) ---

type WorkflowNode struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Category string `json:"category"` // start | todo | in_progress | done
}

type WorkflowEdge struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Target string `json:"target"`
	Label  string `json:"label,omitempty"`
}

// ValidateWorkflowGraph ensures at least one start node, one done node, and reachability to every node.
func ValidateWorkflowGraph(nodes []WorkflowNode, edges []WorkflowEdge) []string {
	var errs []string
	if len(nodes) < 2 {
		return []string{"Workflow must contain at least 2 statuses (start and done)."}
	}
	nodeMap := map[string]WorkflowNode{}
	starts := []string{}
	dones := 0
	for _, n := range nodes {
		nodeMap[n.ID] = n
		if n.Category == "start" {
			starts = append(starts, n.ID)
		}
		if n.Category == "done" {
			dones++
		}
	}
	if len(starts) == 0 {
		errs = append(errs, "Workflow must define a start status.")
	}
	if dones == 0 {
		errs = append(errs, "Workflow must define at least one completion (done) status.")
	}
	adj := map[string][]string{}
	for _, e := range edges {
		if _, ok := nodeMap[e.Source]; !ok {
			errs = append(errs, fmt.Sprintf("Edge %s references unknown source %s.", e.ID, e.Source))
			continue
		}
		if _, ok := nodeMap[e.Target]; !ok {
			errs = append(errs, fmt.Sprintf("Edge %s references unknown target %s.", e.ID, e.Target))
			continue
		}
		adj[e.Source] = append(adj[e.Source], e.Target)
	}
	if len(starts) > 0 {
		visited := map[string]bool{}
		queue := append([]string{}, starts...)
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			if visited[cur] {
				continue
			}
			visited[cur] = true
			for _, nxt := range adj[cur] {
				if !visited[nxt] {
					queue = append(queue, nxt)
				}
			}
		}
		for _, n := range nodes {
			if !visited[n.ID] {
				errs = append(errs, fmt.Sprintf("Status %q is unreachable from start.", n.Label))
			}
		}
	}
	return errs
}
