package validation

import (
	"regexp"
	"strings"
)

var projectKeyRe = regexp.MustCompile(`^[A-Z][A-Z0-9]{1,9}$`)

func IsValidProjectKey(key string) bool {
	return projectKeyRe.MatchString(strings.ToUpper(strings.TrimSpace(key)))
}

func NormalizeProjectKey(key string) string {
	return strings.ToUpper(strings.TrimSpace(key))
}

func IsValidProjectStatus(status string) bool {
	switch status {
	case "planned", "active", "at_risk", "delayed", "completed", "archived":
		return true
	default:
		return false
	}
}

func IsValidPriority(p string) bool {
	switch p {
	case "low", "medium", "high", "critical":
		return true
	default:
		return false
	}
}

func IsValidSeverity(s string) bool {
	switch s {
	case "minor", "major", "critical", "blocker":
		return true
	default:
		return false
	}
}

func IsValidTemplate(t string) bool {
	switch t {
	case "software_development", "kanban", "scrum", "bug_tracking", "customer_support", "business_operations", "blank":
		return true
	default:
		return false
	}
}

func IsValidVisibility(v string) bool {
	switch v {
	case "private", "internal", "client_visible":
		return true
	default:
		return false
	}
}
