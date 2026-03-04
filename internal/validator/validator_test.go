package validator

import "testing"

func TestNew(t *testing.T) {
	tests := []struct {
		name             string
		backspaceEnabled bool
	}{
		{"backspace enabled", true},
		{"backspace disabled", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New(tt.backspaceEnabled)
			if v.BackspaceEnabled() != tt.backspaceEnabled {
				t.Errorf("expected BackspaceEnabled() = %v, got %v", tt.backspaceEnabled, v.BackspaceEnabled())
			}
		})
	}
}

func TestValidateInput(t *testing.T) {
	v := New(true)
	targets := []string{"ka", "ki", "ku", "ke", "ko", "shi", "chi", "tsu"}
	tests := []struct {
		name     string
		input    string
		expected ValidationResult
	}{
		{"empty input is valid prefix", "", ResultValidPrefix},
		{"exact match single char", "a", ResultNoMatch},
		{"exact match ka", "ka", ResultExactMatch},
		{"exact match shi", "shi", ResultExactMatch},
		{"valid prefix k", "k", ResultValidPrefix},
		{"valid prefix sh", "sh", ResultValidPrefix},
		{"valid prefix ts", "ts", ResultValidPrefix},
		{"invalid prefix x", "x", ResultNoMatch},
		{"invalid input xyz", "xyz", ResultNoMatch},
		{"partial match beyond", "kas", ResultNoMatch},
		{"case insensitive KA", "KA", ResultExactMatch},
		{"case insensitive K", "K", ResultValidPrefix},
		{"whitespace trimmed", " ka ", ResultExactMatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := v.ValidateInput(tt.input, targets)
			if result != tt.expected {
				t.Errorf("ValidateInput(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestFindMatch(t *testing.T) {
	v := New(true)
	targets := []string{"ka", "ki", "ku", "ke", "ko"}
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"match first", "ka", 0},
		{"match middle", "ku", 2},
		{"match last", "ko", 4},
		{"no match", "shi", -1},
		{"partial no match", "k", -1},
		{"empty no match", "", -1},
		{"case insensitive", "KA", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := v.FindMatch(tt.input, targets)
			if result != tt.expected {
				t.Errorf("FindMatch(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestShouldRejectInput_BackspaceEnabled(t *testing.T) {
	v := New(true)
	targets := []string{"ka", "ki", "ku"}
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"valid input never rejected", "ka", false},
		{"invalid input not rejected when backspace enabled", "xyz", false},
		{"prefix not rejected", "k", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := v.ShouldRejectInput(tt.input, targets)
			if result != tt.expected {
				t.Errorf("ShouldRejectInput(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestShouldRejectInput_BackspaceDisabled(t *testing.T) {
	v := New(false)
	targets := []string{"ka", "ki", "ku"}
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"exact match not rejected", "ka", false},
		{"valid prefix not rejected", "k", false},
		{"invalid input rejected", "xyz", true},
		{"empty not rejected", "", false},
		{"partial beyond rejected", "kas", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := v.ShouldRejectInput(tt.input, targets)
			if result != tt.expected {
				t.Errorf("ShouldRejectInput(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestHandleBackspace_BackspaceEnabled(t *testing.T) {
	v := New(true)
	tests := []struct {
		name           string
		input          string
		expectedOutput string
		expectedOk     bool
	}{
		{"remove last char", "abc", "ab", true},
		{"remove single char", "a", "", true},
		{"empty stays empty", "", "", true},
		{"unicode handling", "かき", "か", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, ok := v.HandleBackspace(tt.input)
			if output != tt.expectedOutput || ok != tt.expectedOk {
				t.Errorf("HandleBackspace(%q) = (%q, %v), want (%q, %v)",
					tt.input, output, ok, tt.expectedOutput, tt.expectedOk)
			}
		})
	}
}

func TestHandleBackspace_BackspaceDisabled(t *testing.T) {
	v := New(false)
	tests := []struct {
		name           string
		input          string
		expectedOutput string
		expectedOk     bool
	}{
		{"input unchanged", "abc", "abc", false},
		{"single char unchanged", "a", "a", false},
		{"empty unchanged", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, ok := v.HandleBackspace(tt.input)
			if output != tt.expectedOutput || ok != tt.expectedOk {
				t.Errorf("HandleBackspace(%q) = (%q, %v), want (%q, %v)",
					tt.input, output, ok, tt.expectedOutput, tt.expectedOk)
			}
		})
	}
}

func TestValidatorWithEmptyTargets(t *testing.T) {
	v := New(true)
	var targets []string
	if result := v.ValidateInput("ka", targets); result != ResultNoMatch {
		t.Errorf("expected ResultNoMatch for empty targets, got %v", result)
	}
	if result := v.FindMatch("ka", targets); result != -1 {
		t.Errorf("expected -1 for empty targets, got %v", result)
	}
}

func TestValidatorWithSingleTarget(t *testing.T) {
	v := New(false)
	targets := []string{"a"}
	tests := []struct {
		input    string
		expected ValidationResult
	}{
		{"a", ResultExactMatch},
		{"ab", ResultNoMatch},
		{"b", ResultNoMatch},
	}
	for _, tt := range tests {
		result := v.ValidateInput(tt.input, targets)
		if result != tt.expected {
			t.Errorf("ValidateInput(%q) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestValidatorWithOverlappingPrefixes(t *testing.T) {
	v := New(true)
	targets := []string{"shi", "sha", "shu", "sho", "s"}
	tests := []struct {
		input    string
		expected ValidationResult
	}{
		{"s", ResultExactMatch},
		{"sh", ResultValidPrefix},
		{"shi", ResultExactMatch},
		{"shx", ResultNoMatch},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := v.ValidateInput(tt.input, targets)
			if result != tt.expected {
				t.Errorf("ValidateInput(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestMultipleValidatorsIndependent(t *testing.T) {
	v1 := New(true)
	v2 := New(false)
	if v1.BackspaceEnabled() != true {
		t.Error("v1 should have backspace enabled")
	}
	if v2.BackspaceEnabled() != false {
		t.Error("v2 should have backspace disabled")
	}
}
