package service

import (
	"errors"
	"testing"
)

func TestParseRuleCode(t *testing.T) {
	tests := []struct {
		code        string
		wantBirth   []int
		wantSurvive []int
	}{
		{code: "B3/S23", wantBirth: []int{3}, wantSurvive: []int{2, 3}},
		{code: "B36/S23", wantBirth: []int{3, 6}, wantSurvive: []int{2, 3}},
		{code: "B3678/S34678", wantBirth: []int{3, 6, 7, 8}, wantSurvive: []int{3, 4, 6, 7, 8}},
		{code: "B2/S", wantBirth: []int{2}, wantSurvive: nil},
		{code: "B3/S012345678", wantBirth: []int{3}, wantSurvive: []int{0, 1, 2, 3, 4, 5, 6, 7, 8}},
		{code: "B1357/S1357", wantBirth: []int{1, 3, 5, 7}, wantSurvive: []int{1, 3, 5, 7}},
	}

	for _, tc := range tests {
		t.Run(tc.code, func(t *testing.T) {
			t.Logf("parsing rule %s", tc.code)
			set, err := ParseRuleCode(tc.code)
			if err != nil {
				t.Fatalf("ParseRuleCode(%q) error = %v", tc.code, err)
			}

			wantBirth := boolArray(tc.wantBirth)
			wantSurvive := boolArray(tc.wantSurvive)
			for n := 0; n <= 8; n++ {
				if set.Birth[n] != wantBirth[n] {
					t.Errorf("birth[%d] = %v, want %v", n, set.Birth[n], wantBirth[n])
				}
				if set.Survive[n] != wantSurvive[n] {
					t.Errorf("survive[%d] = %v, want %v", n, set.Survive[n], wantSurvive[n])
				}
			}
		})
	}
}

func TestParseRuleCodeInvalid(t *testing.T) {
	invalid := []string{
		"",
		"B3S23",
		"B3/S23/S4",
		"B9/S23",
		"B3/S2x",
		"B33/S23",
		"B3/S22",
		"X3/S23",
		"B-1/S23",
	}

	for _, code := range invalid {
		t.Run(code, func(t *testing.T) {
			t.Logf("expecting parse failure for %q", code)
			if _, err := ParseRuleCode(code); err == nil {
				t.Fatalf("ParseRuleCode(%q) error = nil, want error", code)
			}
		})
	}
}

func TestRuleCatalog(t *testing.T) {
	catalog := RuleCatalog()
	if len(catalog) != 6 {
		t.Fatalf("len(RuleCatalog()) = %d, want 6", len(catalog))
	}

	seenCodes := map[string]bool{}
	seenNames := map[string]bool{}
	hasConway := false
	for _, rule := range catalog {
		t.Logf("checking catalog rule %s (%s)", rule.Name, rule.Code)
		if err := rule.Validate(); err != nil {
			t.Errorf("catalog rule %+v invalid: %v", rule, err)
		}
		if seenCodes[rule.Code] {
			t.Errorf("duplicate catalog code %q", rule.Code)
		}
		if seenNames[rule.Name] {
			t.Errorf("duplicate catalog name %q", rule.Name)
		}
		seenCodes[rule.Code] = true
		seenNames[rule.Name] = true
		if rule.Code == "B3/S23" {
			hasConway = true
		}
	}
	if !hasConway {
		t.Error("rule catalog must include Conway's Life (B3/S23)")
	}

	// Returned catalog must be a copy.
	catalog[0].Name = "mutated"
	again := RuleCatalog()
	if again[0].Name == "mutated" {
		t.Error("RuleCatalog returned shared backing slice")
	}
}

func TestResolveRule(t *testing.T) {
	tests := []struct {
		input    string
		wantCode string
		wantName string
	}{
		{input: "B3/S23", wantCode: "B3/S23", wantName: "Conway's Life"},
		{input: "  B36/S23  ", wantCode: "B36/S23", wantName: "HighLife"},
		{input: "Conway's Life", wantCode: "B3/S23", wantName: "Conway's Life"},
		{input: "highlife", wantCode: "B36/S23", wantName: "HighLife"},
		{input: "Day & Night", wantCode: "B3678/S34678", wantName: "Day & Night"},
		{input: "Seeds", wantCode: "B2/S", wantName: "Seeds"},
		{input: "Life without Death", wantCode: "B3/S012345678", wantName: "Life without Death"},
		{input: "Replicator", wantCode: "B1357/S1357", wantName: "Replicator"},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			rule, set, err := ResolveRule(tc.input)
			if err != nil {
				t.Fatalf("ResolveRule(%q) error = %v", tc.input, err)
			}
			if rule.Code != tc.wantCode || rule.Name != tc.wantName {
				t.Errorf("ResolveRule(%q) = %+v, want code=%q name=%q", tc.input, rule, tc.wantCode, tc.wantName)
			}
			if len(set.Birth) != 9 || len(set.Survive) != 9 {
				t.Error("ResolveRule returned malformed RuleSet")
			}
		})
	}

	if _, _, err := ResolveRule("B0/S0"); !errors.Is(err, ErrUnknownRule) {
		t.Errorf("ResolveRule unknown error = %v, want ErrUnknownRule", err)
	}
}

func TestRuleLookupHelpers(t *testing.T) {
	if _, ok := RuleByCode("B3/S23"); !ok {
		t.Error("RuleByCode(B3/S23) not found")
	}
	if _, ok := RuleByCode("B0/S0"); ok {
		t.Error("RuleByCode(B0/S0) unexpectedly found")
	}
	if _, ok := RuleByName("conway's life"); !ok {
		t.Error("RuleByName should be case-insensitive")
	}
	if _, ok := RuleByName("Unknown"); ok {
		t.Error("RuleByName(Unknown) unexpectedly found")
	}
}

func boolArray(indices []int) [9]bool {
	var out [9]bool
	for _, idx := range indices {
		out[idx] = true
	}
	return out
}
