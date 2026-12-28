package service

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/kiryalovik/goaifactory/internal/model"
)

// ErrUnknownRule is returned when a rule code or name is not in the catalog.
var ErrUnknownRule = errors.New("unknown rule")

// RuleSet holds parsed birth and survival neighbor counts.
type RuleSet struct {
	Birth   [9]bool
	Survive [9]bool
}

var ruleCatalog = []model.Rule{
	{Name: "Conway's Life", Code: "B3/S23"},
	{Name: "HighLife", Code: "B36/S23"},
	{Name: "Day & Night", Code: "B3678/S34678"},
	{Name: "Seeds", Code: "B2/S"},
	{Name: "Life without Death", Code: "B3/S012345678"},
	{Name: "Replicator", Code: "B1357/S1357"},
}

// RuleCatalog returns a copy of the known rule definitions.
func RuleCatalog() []model.Rule {
	catalog := make([]model.Rule, len(ruleCatalog))
	copy(catalog, ruleCatalog)
	return catalog
}

// RuleByCode looks up a catalog rule by its B/S code.
func RuleByCode(code string) (model.Rule, bool) {
	for _, rule := range ruleCatalog {
		if rule.Code == code {
			return rule, true
		}
	}
	return model.Rule{}, false
}

// RuleByName looks up a catalog rule by name, case-insensitively.
func RuleByName(name string) (model.Rule, bool) {
	for _, rule := range ruleCatalog {
		if strings.EqualFold(rule.Name, strings.TrimSpace(name)) {
			return rule, true
		}
	}
	return model.Rule{}, false
}

// ResolveRule finds a catalog rule by code or name and returns its parsed set.
func ResolveRule(identifier string) (model.Rule, RuleSet, error) {
	trimmed := strings.TrimSpace(identifier)
	if rule, ok := RuleByCode(trimmed); ok {
		ruleSet, err := ParseRuleCode(rule.Code)
		if err != nil {
			return model.Rule{}, RuleSet{}, fmt.Errorf("parse catalog rule %q: %w", rule.Code, err)
		}
		slog.Default().Debug("[service] rule selected", "code", rule.Code, "name", rule.Name)
		return rule, ruleSet, nil
	}
	if rule, ok := RuleByName(trimmed); ok {
		ruleSet, err := ParseRuleCode(rule.Code)
		if err != nil {
			return model.Rule{}, RuleSet{}, fmt.Errorf("parse catalog rule %q: %w", rule.Code, err)
		}
		slog.Default().Debug("[service] rule selected", "code", rule.Code, "name", rule.Name)
		return rule, ruleSet, nil
	}
	return model.Rule{}, RuleSet{}, fmt.Errorf("resolve rule %q: %w", identifier, ErrUnknownRule)
}

// ParseRuleCode parses B.../S... notation into birth and survival neighbor sets.
func ParseRuleCode(code string) (RuleSet, error) {
	if err := model.ValidateRuleCode(code); err != nil {
		return RuleSet{}, err
	}

	parts := strings.Split(code, "/")
	var set RuleSet
	for _, r := range parts[0][1:] {
		set.Birth[int(r-'0')] = true
	}
	for _, r := range parts[1][1:] {
		set.Survive[int(r-'0')] = true
	}

	slog.Default().Debug("[service] rule parsed", "code", code, "birth", parts[0][1:], "survive", parts[1][1:])
	return set, nil
}
