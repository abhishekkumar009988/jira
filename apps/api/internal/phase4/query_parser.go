package phase4

import (
	"fmt"
	"strings"
)

// QueryCondition represents one parsed, allowlisted structured search condition.
type QueryCondition struct {
	Field    string   `json:"field"`
	Operator string   `json:"operator"` // =, !=, <, >, <=, >=, IN
	Values   []string `json:"values"`
}

var allowedQueryFields = map[string]string{
	"project":  "p.key",
	"status":   "st.name",
	"priority": "wi.priority",
	"severity": "wi.severity",
	"type":     "wt.key",
	"assignee": "wi.primary_owner_id",
	"duedate":  "wi.due_date",
	"blocked":  "wi.is_blocked",
}

// ParseStructuredQuery parses a simple AND-joined structured query into allowlisted conditions.
// Examples:
//   project = STAR AND status = "In Progress"
//   assignee = currentUser()
//   priority IN ("Critical", "High")
//   dueDate < today() AND status != "Done"
func ParseStructuredQuery(raw string) ([]QueryCondition, error) {
	q := strings.TrimSpace(raw)
	if q == "" {
		return nil, nil
	}
	if len(q) > 512 {
		return nil, fmt.Errorf("query exceeds maximum length (512 chars)")
	}
	// Split on case-insensitive " AND " outside quotes
	parts := splitAnd(q)
	out := make([]QueryCondition, 0, len(parts))
	for _, part := range parts {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		cond, err := parseOneCond(p)
		if err != nil {
			return nil, err
		}
		out = append(out, cond)
	}
	return out, nil
}

func splitAnd(s string) []string {
	var parts []string
	var buf strings.Builder
	inQuote := false
	for i := 0; i < len(s); i++ {
		if s[i] == '"' {
			inQuote = !inQuote
			buf.WriteByte(s[i])
			continue
		}
		if !inQuote && i+5 <= len(s) && strings.EqualFold(s[i:i+5], " AND ") {
			parts = append(parts, buf.String())
			buf.Reset()
			i += 4
			continue
		}
		buf.WriteByte(s[i])
	}
	parts = append(parts, buf.String())
	return parts
}

func parseOneCond(s string) (QueryCondition, error) {
	upper := strings.ToUpper(s)
	if idx := strings.Index(upper, " IN "); idx > 0 {
		field := strings.ToLower(strings.TrimSpace(s[:idx]))
		if _, ok := allowedQueryFields[field]; !ok {
			return QueryCondition{}, fmt.Errorf("unsupported search field %q", field)
		}
		rhs := strings.TrimSpace(s[idx+4:])
		if !strings.HasPrefix(rhs, "(") || !strings.HasSuffix(rhs, ")") {
			return QueryCondition{}, fmt.Errorf("IN values must be enclosed in parentheses")
		}
		inner := strings.TrimSpace(rhs[1 : len(rhs)-1])
		rawVals := strings.Split(inner, ",")
		vals := make([]string, 0, len(rawVals))
		for _, v := range rawVals {
			tv := strings.Trim(strings.TrimSpace(v), `"`)
			if tv != "" {
				vals = append(vals, tv)
			}
		}
		if len(vals) == 0 {
			return QueryCondition{}, fmt.Errorf("IN requires at least one value")
		}
		return QueryCondition{Field: field, Operator: "IN", Values: vals}, nil
	}
	for _, op := range []string{"!=", "<=", ">=", "=", "<", ">"} {
		if idx := strings.Index(s, op); idx > 0 {
			field := strings.ToLower(strings.TrimSpace(s[:idx]))
			if _, ok := allowedQueryFields[field]; !ok {
				return QueryCondition{}, fmt.Errorf("unsupported search field %q", field)
			}
			val := strings.Trim(strings.TrimSpace(s[idx+len(op):]), `"`)
			if val == "" {
				return QueryCondition{}, fmt.Errorf("empty value for field %q", field)
			}
			return QueryCondition{Field: field, Operator: op, Values: []string{val}}, nil
		}
	}
	return QueryCondition{}, fmt.Errorf("could not parse condition %q", s)
}

// BuildParameterizedWhere converts parsed conditions into parameterized SQL fragments starting at argStart.
func BuildParameterizedWhere(conds []QueryCondition, currentUserID string, argStart int) ([]string, []any, error) {
	clauses := []string{}
	args := []any{}
	idx := argStart
	for _, c := range conds {
		col, ok := allowedQueryFields[c.Field]
		if !ok {
			return nil, nil, fmt.Errorf("disallowed field %q", c.Field)
		}
		if c.Operator == "IN" {
			phs := make([]string, 0, len(c.Values))
			for _, v := range c.Values {
				if c.Field == "priority" || c.Field == "severity" || c.Field == "type" {
					v = strings.ToLower(v)
				}
				phs = append(phs, fmt.Sprintf("$%d", idx))
				args = append(args, v)
				idx++
			}
			clauses = append(clauses, fmt.Sprintf("%s IN (%s)", col, strings.Join(phs, ", ")))
			continue
		}
		val := c.Values[0]
		if c.Field == "assignee" && strings.EqualFold(val, "currentUser()") {
			val = currentUserID
		}
		if c.Field == "duedate" && strings.EqualFold(val, "today()") {
			clauses = append(clauses, fmt.Sprintf("%s %s CURRENT_DATE", col, c.Operator))
			continue
		}
		if c.Field == "blocked" {
			b := strings.EqualFold(val, "true") || val == "1"
			clauses = append(clauses, fmt.Sprintf("%s %s $%d", col, c.Operator, idx))
			args = append(args, b)
			idx++
			continue
		}
		if c.Field == "priority" || c.Field == "severity" || c.Field == "type" {
			val = strings.ToLower(val)
		}
		clauses = append(clauses, fmt.Sprintf("%s %s $%d", col, c.Operator, idx))
		args = append(args, val)
		idx++
	}
	return clauses, args, nil
}
