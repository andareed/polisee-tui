package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/andareed/polisee-tui/internal/policy"
	"github.com/charmbracelet/x/ansi"
)

func TestIncompleteExportWarnsOnLoadAndWhileBrowsing(t *testing.T) {
	doc, err := policy.Load(context.Background(), strings.NewReader(`<RULES>
<RULE ID="r" NAME="Incomplete policy"><ACTION ID="missing-first" DISABLED="false"/><ACTION NAME="VALID_PARAMETERLESS_ACTION"/>
<RULE_CHAIN><INNER_RULE ID="child" NAME="Incomplete child"><ACTION ID="missing-child" DISABLED="true"/></INNER_RULE></RULE_CHAIN></RULE>
<RULE ID="other" NAME="Other policy"><ACTION ID="missing-other"/></RULE></RULES>`), "incomplete.xml")
	if err != nil {
		t.Fatal(err)
	}
	m := New(doc)
	if m.overlay != exportWarningOverlay || m.actionWarningSummary() != "Incomplete export: 3 missing action definitions across 2 policies" {
		t.Fatalf("load did not warn: %v, %s", m.overlay, m.actionWarningSummary())
	}
	_, lines := m.overlayContent()
	text := strings.Join(lines, "\n")
	for _, want := range []string{"tech-support", "missing-first", "missing-child", "missing-other", "Rule ID child"} {
		if !strings.Contains(text, want) {
			t.Fatalf("load warning lacks %q: %s", want, text)
		}
	}
	press(m, tea.KeyEnter)
	if m.overlay != noOverlay || !strings.Contains(ansi.Strip(m.View().Content), "Incomplete export: 3 missing action definitions") {
		t.Fatal("acknowledging the load warning removed the persistent warning")
	}
	m.selected = "rule:child"
	m.rebuildDetails()
	var detail []string
	for _, row := range m.detail {
		detail = append(detail, ansi.Strip(row.Text))
	}
	text = strings.Join(detail, "\n")
	if !strings.Contains(text, "Action definition unavailable") || !strings.Contains(text, "[Disabled]") || !strings.Contains(text, "missing-child") {
		t.Fatalf("incomplete disabled action lost its warning, state or ID: %s", text)
	}
	press(m, 'w')
	if m.overlay != exportWarningOverlay {
		t.Fatal("cannot reopen the load warning")
	}
	press(m, tea.KeyEscape)
	m.loadSequence++
	m.Update(loadResult{sequence: m.loadSequence, err: errors.New("invalid XML")})
	if len(m.actionWarnings()) != 3 {
		t.Fatal("failed replacement discarded the current document's warnings")
	}
	m.loadSequence++
	m.Update(loadResult{sequence: m.loadSequence, doc: doc, path: "incomplete.xml"})
	if m.overlay != exportWarningOverlay {
		t.Fatal("reloading an incomplete export did not warn again")
	}
	complete, err := policy.LoadDemo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	m.loadSequence++
	m.Update(loadResult{sequence: m.loadSequence, doc: complete})
	if m.overlay != noOverlay || len(m.actionWarnings()) != 0 || strings.Contains(ansi.Strip(m.View().Content), "Incomplete export") {
		t.Fatal("complete replacement retained the warning")
	}
}
