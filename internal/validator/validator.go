package validator

import "strings"

type ValidationResult int

const (
	ResultNoMatch ValidationResult = iota
	ResultValidPrefix
	ResultExactMatch
)

type Validator struct {
	backspaceEnabled bool
}

func New(backspaceEnabled bool) *Validator {
	return &Validator{backspaceEnabled: backspaceEnabled}
}

func (v *Validator) BackspaceEnabled() bool {
	return v.backspaceEnabled
}

func (v *Validator) ValidateInput(input string, validTargets []string) ValidationResult {
	answer := strings.TrimSpace(strings.ToLower(input))
	if answer == "" {
		return ResultValidPrefix
	}
	for _, target := range validTargets {
		if answer == target {
			return ResultExactMatch
		}
	}
	for _, target := range validTargets {
		if strings.HasPrefix(target, answer) {
			return ResultValidPrefix
		}
	}
	return ResultNoMatch
}

func (v *Validator) FindMatch(input string, validTargets []string) int {
	answer := strings.TrimSpace(strings.ToLower(input))
	for i, target := range validTargets {
		if answer == target {
			return i
		}
	}
	return -1
}

func (v *Validator) ShouldRejectInput(input string, validTargets []string) bool {
	if v.backspaceEnabled {
		return false
	}
	result := v.ValidateInput(input, validTargets)
	return result == ResultNoMatch
}

func (v *Validator) HandleBackspace(input string) (string, bool) {
	if !v.backspaceEnabled {
		return input, false
	}
	if len(input) > 0 {
		runes := []rune(input)
		return string(runes[:len(runes)-1]), true
	}
	return input, true
}
