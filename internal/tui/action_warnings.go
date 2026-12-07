package tui

import (
	"fmt"

	"github.com/andareed/polisee-lib"
)

func (m *Model) actionWarnings() []polisee.Diagnostic {
	var notes []polisee.Diagnostic
	for _, note := range m.doc.Diagnostics {
		if note.Code == "missing-action-definition" {
			notes = append(notes, note)
		}
	}
	return notes
}

func (m *Model) actionWarningSummary() string {
	notes := m.actionWarnings()
	policies := map[string]bool{}
	for _, note := range notes {
		key := "rule:" + note.RuleID
		for node := m.doc.Nodes[key]; node != nil && node.Rule != nil && node.Rule.ParentID != ""; node = m.doc.Nodes[key] {
			key = node.Parent
		}
		policies[key] = true
	}
	actionWord, policyWord := "definitions", "policies"
	if len(notes) == 1 {
		actionWord = "definition"
	}
	if len(policies) == 1 {
		policyWord = "policy"
	}
	return fmt.Sprintf("Incomplete export: %d missing action %s across %d %s", len(notes), actionWord, len(policies), policyWord)
}
