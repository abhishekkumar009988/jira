package validation

import "testing"

func TestProjectKeyValidation(t *testing.T) {
	valid := []string{"STAR", "PLANT", "BILL", "A1", "PROJ2027"}
	for _, k := range valid {
		if !IsValidProjectKey(k) {
			t.Errorf("expected %q to be valid", k)
		}
	}
	invalid := []string{"", "A", "1STAR", "STAR-1", "TOOLONGPROJECTKEY", "ab$c"}
	for _, k := range invalid {
		if IsValidProjectKey(k) {
			t.Errorf("expected %q to be invalid", k)
		}
	}
}

func TestEnumValidators(t *testing.T) {
	if !IsValidPriority("critical") || IsValidPriority("urgent") {
		t.Errorf("priority validation mismatch")
	}
	if !IsValidTemplate("kanban") || IsValidTemplate("invalid") {
		t.Errorf("template validation mismatch")
	}
	if !IsValidProjectStatus("at_risk") || IsValidProjectStatus("paused") {
		t.Errorf("status validation mismatch")
	}
}
